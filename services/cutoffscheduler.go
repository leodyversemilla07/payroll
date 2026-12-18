package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// ErrCutoffOrganizationNotFound means the organization does not exist.
var ErrCutoffOrganizationNotFound = errors.New("cutoff: the organization was not found")

// CutoffPeriod is the semi-monthly cutoff the Philippine calendar follows.
//
// The first cutoff covers the first fifteen days of the month, and the
// second cutoff covers the rest of it.
type CutoffPeriod struct {
	Year     int    `json:"year"`
	Month    int    `json:"month"`
	Sequence string `json:"sequence"`

	StartDate date.Date `json:"start_date"`
	EndDate   date.Date `json:"end_date"`

	// PaymentDateTarget is the day the payroll of the cutoff is paid on.
	PaymentDateTarget date.Date `json:"payment_date_target"`

	// DaysRemaining are the days between the reference date and the end of
	// the cutoff.
	DaysRemaining int `json:"days_remaining"`

	// IsApproachingDeadline tells that the cutoff ends in three days or
	// less.
	IsApproachingDeadline bool `json:"is_approaching_deadline"`
}

// CutoffReadiness is what the attendance and the leave tell about the
// cutoff.
type CutoffReadiness struct {
	TotalActiveEmployees   int `json:"total_active_employees"`
	EmployeesWithAnomalies int `json:"employees_with_anomalies"`
	PendingLeaveRequests   int `json:"pending_leave_requests"`
}

// CutoffAlert tells how ready the payroll of the cutoff is.
type CutoffAlert struct {
	OrganizationID   string `json:"organization_id"`
	OrganizationName string `json:"organization_name"`

	Cutoff CutoffPeriod `json:"cutoff"`

	// PayrollRunStatus is NOT_STARTED when the organization never ran the
	// cutoff.
	PayrollRunStatus string `json:"payroll_run_status"`

	ExistingRunID string `json:"existing_run_id"`

	AttendanceSummary CutoffReadiness `json:"attendance_summary"`

	// ReadinessPercentage is the score of the cutoff, from 0 to 100. It is
	// a readiness score, not a statement that the payroll is correct.
	ReadinessPercentage int `json:"readiness_percentage"`

	Alerts []string `json:"alerts"`
}

// CalculateCutoffPeriod reads the cutoff the reference date belongs to.
//
// The calendar is the civil calendar of the Philippines: the reference date
// is read eight hours ahead of UTC.
func CalculateCutoffPeriod(referenceDate time.Time) CutoffPeriod {
	manila := referenceDate.UTC().Add(8 * time.Hour)

	year := manila.Year()
	month := int(manila.Month())
	day := manila.Day()

	period := CutoffPeriod{Year: year, Month: month}

	if day <= 15 {
		period.Sequence = string(models.CutoffFirst)
		period.StartDate = date.Date{Year: year, Month: time.Month(month), Day: 1}
		period.EndDate = date.Date{Year: year, Month: time.Month(month), Day: 15}
		period.PaymentDateTarget = date.Date{Year: year, Month: time.Month(month), Day: 20}
		period.DaysRemaining = max(0, 15-day)
	} else {
		lastDay := daysInMonth(year, month)

		period.Sequence = string(models.CutoffSecond)
		period.StartDate = date.Date{Year: year, Month: time.Month(month), Day: 16}
		period.EndDate = date.Date{Year: year, Month: time.Month(month), Day: lastDay}

		nextMonth, nextYear := month+1, year
		if month == 12 {
			nextMonth, nextYear = 1, year+1
		}

		period.PaymentDateTarget = date.Date{Year: nextYear, Month: time.Month(nextMonth), Day: 5}
		period.DaysRemaining = max(0, lastDay-day)
	}

	period.IsApproachingDeadline = period.DaysRemaining <= 3

	return period
}

// CheckCutoffAlerts reads how ready the payroll of the cutoff is.
//
// The score is a readiness score: it says what is missing, not that the
// payroll is correct.
func CheckCutoffAlerts(ctx context.Context, organizationID string, referenceDate time.Time) (CutoffAlert, error) {
	var alert CutoffAlert

	organization, err := model.Query[models.Organization]().
		Where("id", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return alert, ErrCutoffOrganizationNotFound
		}

		return alert, err
	}

	cutoff := CalculateCutoffPeriod(referenceDate)

	alert.OrganizationID = organization.ID
	alert.OrganizationName = organization.Name
	alert.Cutoff = cutoff
	alert.PayrollRunStatus = "NOT_STARTED"
	alert.Alerts = []string{}

	run, err := model.Query[models.PayrollRun]().
		Where("organizationId", "=", organizationID).
		Where("cutoffSequence", "=", cutoff.Sequence).
		Where("cutoffStartDate", ">=", cutoff.StartDate).
		Where("cutoffEndDate", "<=", cutoff.EndDate).
		OrderByDesc("createdAt").
		First(ctx)
	if err == nil {
		alert.PayrollRunStatus = string(run.Status)
		alert.ExistingRunID = run.ID
	} else if !errors.Is(err, sql.ErrNoRows) {
		return alert, err
	}

	active, err := model.Query[models.Employee]().
		Where("organizationId", "=", organizationID).
		Where("employmentStatus", "=", "ACTIVE").
		Count(ctx)
	if err != nil {
		return alert, err
	}

	alert.AttendanceSummary.TotalActiveEmployees = active

	anomalies, err := model.Query[models.DailyTimeRecord]().
		WhereIn("employeeId", model.Query[models.Employee]().
			Where("organizationId", "=", organizationID).
			Where("employmentStatus", "=", "ACTIVE").
			Select("id")).
		Where("date", ">=", cutoff.StartDate).
		Where("date", "<=", cutoff.EndDate).
		WhereGroup(func(q *model.Builder[models.DailyTimeRecord]) *model.Builder[models.DailyTimeRecord] {
			return q.WhereNull("timeIn").
				OrWhere("timeOut", "=", nil).
				OrWhere("isApproved", "=", false)
		}).
		Count(ctx)
	if err != nil {
		return alert, err
	}

	alert.AttendanceSummary.EmployeesWithAnomalies = anomalies

	pending, err := model.Query[models.LeaveRequest]().
		WhereIn("employeeId", model.Query[models.Employee]().
			Where("organizationId", "=", organizationID).
			Select("id")).
		Where("status", "=", models.LeavePending).
		Where("startDate", "<=", cutoff.EndDate).
		Where("endDate", ">=", cutoff.StartDate).
		Count(ctx)
	if err != nil {
		return alert, err
	}

	alert.AttendanceSummary.PendingLeaveRequests = pending

	switch models.PayrollStatus(alert.PayrollRunStatus) {
	case "NOT_STARTED":
		if cutoff.IsApproachingDeadline {
			alert.Alerts = append(alert.Alerts, fmt.Sprintf(
				"The %s ends in %d day(s) on %s. The payroll run was never drafted.",
				cutoff.Sequence, cutoff.DaysRemaining, cutoff.EndDate.String(),
			))
		} else {
			alert.Alerts = append(alert.Alerts, fmt.Sprintf(
				"The cutoff runs from %s to %s. The payment day is %s.",
				cutoff.StartDate.String(), cutoff.EndDate.String(), cutoff.PaymentDateTarget.String(),
			))
		}
	case models.PayrollDraft:
		alert.Alerts = append(alert.Alerts, fmt.Sprintf(
			"A draft payroll run exists for the %s. It waits for the approval of another person.",
			cutoff.Sequence,
		))
	case models.PayrollApproved:
		alert.Alerts = append(alert.Alerts, fmt.Sprintf(
			"The payroll run of the %s is approved. It is ready for disbursement on %s.",
			cutoff.Sequence, cutoff.PaymentDateTarget.String(),
		))
	case models.PayrollDisbursed:
		alert.Alerts = append(alert.Alerts, fmt.Sprintf(
			"The payroll run of the %s is disbursed. The payslips are available.",
			cutoff.Sequence,
		))
	}

	if anomalies > 0 {
		alert.Alerts = append(alert.Alerts, fmt.Sprintf(
			"%d employee(s) have an unclosed or a missing punch in this cutoff.",
			anomalies,
		))
	}

	if pending > 0 {
		alert.Alerts = append(alert.Alerts, fmt.Sprintf(
			"%d pending leave request(s) of this cutoff wait for a decision before the payroll is computed.",
			pending,
		))
	}

	score := 100

	switch models.PayrollStatus(alert.PayrollRunStatus) {
	case "NOT_STARTED":
		score -= 30
	case models.PayrollDraft:
		score -= 15
	}

	if anomalies > 0 {
		score -= min(40, anomalies*10)
	}

	if pending > 0 {
		score -= min(30, pending*5)
	}

	alert.ReadinessPercentage = max(0, min(100, score))

	return alert, nil
}

// daysInMonth reads the number of days of the month.
func daysInMonth(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
