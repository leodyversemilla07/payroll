package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// ErrPayslipEmail means the payslip cannot be emailed.
var ErrPayslipEmail = errors.New("payslip: the payslip cannot be emailed")

// EmailPayslip queues the payslip of one employee.
//
// The payslip travels as the protected PDF, and the body names the employer,
// the cutoff, and how the document opens. The pay itself stays inside the
// attachment. Queuing is not delivery: the email goes to the mail queue, and
// the transport decides whether it is logged or sent.
func EmailPayslip(ctx context.Context, payslipID, organizationID string) error {
	return emailOnePayslip(ctx, payslipID, organizationID)
}

// EmailRunPayslips queues the payslip of every employee of a run, and returns
// how many were queued.
//
// An employee without an email address stops the run: a payslip that cannot be
// delivered is a fact the employer needs to see, not a silence to swallow.
func EmailRunPayslips(ctx context.Context, runID, organizationID string) (int, error) {
	run, err := model.Query[models.PayrollRun]().
		Where("id", "=", runID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrPayrollRunNotFound
		}

		return 0, err
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	queued := 0

	for _, payslip := range payslips {
		if err := emailOnePayslip(ctx, payslip.ID, organizationID); err != nil {
			return queued, err
		}

		queued++
	}

	return queued, nil
}

// emailOnePayslip renders the document of one payslip and queues its email.
func emailOnePayslip(ctx context.Context, payslipID, organizationID string) error {
	document, err := PayslipPDF(ctx, payslipID, organizationID)
	if err != nil {
		return err
	}

	if document.Employee == nil || strings.TrimSpace(document.Employee.Email) == "" {
		return fmt.Errorf("%w: the employee has no email address to send the payslip to", ErrPayslipEmail)
	}

	message := mails.PayslipEmail{
		EmployeeName:      document.Employee.FullName(),
		EmployeeEmail:     document.Employee.Email,
		OrganizationName:  document.Organization.Name,
		CutoffDescription: cutoffDescription(document.Run),
		PaymentDate:       document.Run.PaymentDate.String(),
		PasswordHint:      document.PasswordHint,
		PDF:               document.Data,
		FileName:          document.FileName,
	}

	return mail.Queue(ctx, message)
}

// cutoffDescription names the cutoff a run covers.
func cutoffDescription(run *models.PayrollRun) string {
	if run == nil {
		return ""
	}

	return fmt.Sprintf("%s to %s", run.CutoffStartDate, run.CutoffEndDate)
}
