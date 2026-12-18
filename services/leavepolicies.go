package services

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// The failures of the leave policies.
var (
	// ErrLeavePolicyNotFound means the policy does not belong to the
	// organization.
	ErrLeavePolicyNotFound = errors.New("leave policies: the policy does not belong to the organization")

	// ErrLeavePolicyExists means the organization already has a policy of
	// this leave type.
	ErrLeavePolicyExists = errors.New("leave policies: the organization already has a policy of this leave type")

	// ErrLeavePolicyInvalid means the values of the policy are impossible.
	ErrLeavePolicyInvalid = errors.New("leave policies: the leave type must be an uppercase code of 50 characters, the annual credits must be whole or half days from 0 to 365, the eligibility must be from 0 to 120 months, and a capped carryover needs a positive maximum in whole or half days")

	// ErrLeavePolicyPeriod means the period of the accrual does not fit the
	// frequency.
	ErrLeavePolicyPeriod = errors.New("leave policies: the monthly period is a month from 1 to 12, the quarterly period is a quarter from 1 to 4, and the annual period is 1")

	// ErrLeavePolicyCarryoverYear means the carryover does not go to the
	// year that follows.
	ErrLeavePolicyCarryoverYear = errors.New("leave policies: the carryover goes to the year that follows the year it comes from")

	// ErrLeavePolicyNoPolicies means no active policy matches the run.
	ErrLeavePolicyNoPolicies = errors.New("leave policies: no active policy matches the run")
)

// LeavePolicyInput is the policy of a leave type.
type LeavePolicyInput struct {
	OrganizationID string

	LeaveType        string
	AnnualCredits    numeric.Decimal
	AccrualFrequency models.AccrualFrequency
	CarryoverPolicy  models.CarryoverPolicy

	// MaxCarryoverDays caps the carryover. It is required when the
	// carryover is capped.
	MaxCarryoverDays *numeric.Decimal

	EligibleAfterMonths int
	IsActive            bool

	Actor AuditActor
}

// LeavePolicyUpdateInput is the change of a policy. The fields that are not
// carried keep the value they had.
type LeavePolicyUpdateInput struct {
	OrganizationID string

	AnnualCredits    *numeric.Decimal
	AccrualFrequency *models.AccrualFrequency
	CarryoverPolicy  *models.CarryoverPolicy
	MaxCarryoverDays *numeric.Decimal

	// ClearMaxCarryoverDays removes the cap of the carryover.
	ClearMaxCarryoverDays bool

	EligibleAfterMonths *int
	IsActive            *bool

	Actor AuditActor
}

// CreateLeavePolicy writes the policy of a leave type.
func CreateLeavePolicy(ctx context.Context, input LeavePolicyInput) (models.LeavePolicy, error) {
	var policy models.LeavePolicy

	leaveType := strings.ToUpper(strings.TrimSpace(input.LeaveType))

	if err := validateLeavePolicy(leaveType, input.AnnualCredits, input.CarryoverPolicy, input.MaxCarryoverDays, input.EligibleAfterMonths); err != nil {
		return policy, err
	}

	err := Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.LeavePolicy]().
			Where("organizationId", "=", input.OrganizationID).
			Where("leaveType", "=", leaveType).
			First(ctx)
		if err == nil {
			_ = existing

			return ErrLeavePolicyExists
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		createdByID := input.Actor.UserID

		policy = models.LeavePolicy{
			ID:                  models.NewID(),
			OrganizationID:      input.OrganizationID,
			LeaveType:           leaveType,
			AnnualCredits:       input.AnnualCredits,
			AccrualFrequency:    input.AccrualFrequency,
			CarryoverPolicy:     input.CarryoverPolicy,
			MaxCarryoverDays:    input.MaxCarryoverDays,
			EligibleAfterMonths: input.EligibleAfterMonths,
			IsActive:            input.IsActive,
			CreatedByID:         &createdByID,
		}

		if err := model.Create(ctx, &policy); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrLeavePolicyExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "LeavePolicy",
			EntityID:   policy.ID,
			NewValue: map[string]any{
				"leave_type":            policy.LeaveType,
				"annual_credits":        policy.AnnualCredits,
				"accrual_frequency":     policy.AccrualFrequency,
				"carryover_policy":      policy.CarryoverPolicy,
				"max_carryover_days":    policy.MaxCarryoverDays,
				"eligible_after_months": policy.EligibleAfterMonths,
				"is_active":             policy.IsActive,
			},
		})
	})
	if err != nil {
		return models.LeavePolicy{}, err
	}

	return policy, nil
}

// UpdateLeavePolicy changes the policy of a leave type.
func UpdateLeavePolicy(ctx context.Context, id string, input LeavePolicyUpdateInput) (models.LeavePolicy, error) {
	var policy models.LeavePolicy

	err := Serializable(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.LeavePolicy]().
			Where("id", "=", id).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLeavePolicyNotFound
			}

			return err
		}

		annualCredits := current.AnnualCredits
		if input.AnnualCredits != nil {
			annualCredits = *input.AnnualCredits
		}

		accrualFrequency := current.AccrualFrequency
		if input.AccrualFrequency != nil {
			accrualFrequency = *input.AccrualFrequency
		}

		carryoverPolicy := current.CarryoverPolicy
		if input.CarryoverPolicy != nil {
			carryoverPolicy = *input.CarryoverPolicy
		}

		maxCarryoverDays := current.MaxCarryoverDays
		switch {
		case input.MaxCarryoverDays != nil:
			maxCarryoverDays = input.MaxCarryoverDays
		case input.ClearMaxCarryoverDays:
			maxCarryoverDays = nil
		}

		eligibleAfterMonths := current.EligibleAfterMonths
		if input.EligibleAfterMonths != nil {
			eligibleAfterMonths = *input.EligibleAfterMonths
		}

		if err := validateLeavePolicy(current.LeaveType, annualCredits, carryoverPolicy, maxCarryoverDays, eligibleAfterMonths); err != nil {
			return err
		}

		values := db.Values{
			"annualCredits":       annualCredits,
			"accrualFrequency":    accrualFrequency,
			"carryoverPolicy":     carryoverPolicy,
			"eligibleAfterMonths": eligibleAfterMonths,
		}

		if carryoverPolicy != models.CarryoverCapped {
			maxCarryoverDays = nil
		}

		values["maxCarryoverDays"] = maxCarryoverDays

		if input.IsActive != nil {
			values["isActive"] = *input.IsActive
		}

		updated, err := db.Table("LeavePolicy").
			Where("id", "=", current.ID).
			Update(ctx, values)
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrLeavePolicyNotFound
		}

		policy, err = model.Query[models.LeavePolicy]().
			Where("id", "=", current.ID).
			First(ctx)
		if err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "LeavePolicy",
			EntityID:   current.ID,
			PreviousValue: map[string]any{
				"annual_credits":        current.AnnualCredits,
				"accrual_frequency":     current.AccrualFrequency,
				"carryover_policy":      current.CarryoverPolicy,
				"max_carryover_days":    current.MaxCarryoverDays,
				"eligible_after_months": current.EligibleAfterMonths,
				"is_active":             current.IsActive,
			},
			NewValue: map[string]any{
				"annual_credits":        policy.AnnualCredits,
				"accrual_frequency":     policy.AccrualFrequency,
				"carryover_policy":      policy.CarryoverPolicy,
				"max_carryover_days":    policy.MaxCarryoverDays,
				"eligible_after_months": policy.EligibleAfterMonths,
				"is_active":             policy.IsActive,
			},
		})
	})
	if err != nil {
		return models.LeavePolicy{}, err
	}

	return policy, nil
}

// DeleteLeavePolicy removes the policy of a leave type. The balances of the
// employees stay: they are the credits they earned, not the rule that
// granted them.
func DeleteLeavePolicy(ctx context.Context, id, organizationID string, actor AuditActor) error {
	return Serializable(ctx, func(ctx context.Context) error {
		policy, err := model.Query[models.LeavePolicy]().
			Where("id", "=", id).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLeavePolicyNotFound
			}

			return err
		}

		removed, err := db.Table("LeavePolicy").Where("id", "=", policy.ID).Delete(ctx)
		if err != nil {
			return err
		}

		if removed != 1 {
			return ErrLeavePolicyNotFound
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "DELETE",
			EntityType: "LeavePolicy",
			EntityID:   policy.ID,
			PreviousValue: map[string]any{
				"leave_type":       policy.LeaveType,
				"annual_credits":   policy.AnnualCredits,
				"carryover_policy": policy.CarryoverPolicy,
				"is_active":        policy.IsActive,
			},
		})
	})
}

// ListLeavePolicies reads the policies of the organization.
func ListLeavePolicies(ctx context.Context, organizationID string, includeInactive bool) ([]models.LeavePolicy, error) {
	query := model.Query[models.LeavePolicy]().
		Where("organizationId", "=", organizationID)

	if !includeInactive {
		query = query.Where("isActive", "=", true)
	}

	return query.OrderBy("leaveType").Get(ctx)
}

// validateLeavePolicy checks the values of the policy.
func validateLeavePolicy(leaveType string, annualCredits numeric.Decimal, carryoverPolicy models.CarryoverPolicy, maxCarryoverDays *numeric.Decimal, eligibleAfterMonths int) error {
	if !leavePolicyCode.MatchString(leaveType) {
		return ErrLeavePolicyInvalid
	}

	if annualCredits.Sign() < 0 ||
		annualCredits.Cmp(numeric.MustParse("365")) > 0 ||
		!halfDay(annualCredits) {
		return ErrLeavePolicyInvalid
	}

	if eligibleAfterMonths < 0 || eligibleAfterMonths > 120 {
		return ErrLeavePolicyInvalid
	}

	if carryoverPolicy == models.CarryoverCapped {
		if maxCarryoverDays == nil ||
			maxCarryoverDays.Sign() <= 0 ||
			maxCarryoverDays.Cmp(numeric.MustParse("365")) > 0 ||
			!halfDay(*maxCarryoverDays) {
			return ErrLeavePolicyInvalid
		}
	}

	return nil
}

// accrualPeriod validates the period of the accrual and reads the day the
// tenure is measured on.
func accrualPeriod(year int, frequency models.AccrualFrequency, period int) (time.Time, error) {
	switch frequency {
	case models.AccrualMonthly:
		if period < 1 || period > 12 {
			return time.Time{}, ErrLeavePolicyPeriod
		}

		return time.Date(year, time.Month(period)+1, 0, 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC), nil
	case models.AccrualQuarterly:
		if period < 1 || period > 4 {
			return time.Time{}, ErrLeavePolicyPeriod
		}

		return time.Date(year, time.Month(period*3)+1, 0, 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC), nil
	case models.AccrualAnnual:
		if period != 1 {
			return time.Time{}, ErrLeavePolicyPeriod
		}

		return time.Date(year, time.December, 31, 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC), nil
	default:
		return time.Time{}, ErrLeavePolicyInvalid
	}
}

// tenureMonths counts the months the employee served on the day.
func tenureMonths(hireDate, asOf time.Time) int {
	hire := time.Date(hireDate.UTC().Year(), hireDate.UTC().Month(), hireDate.UTC().Day(), 0, 0, 0, 0, time.UTC)
	asOfDate := time.Date(asOf.UTC().Year(), asOf.UTC().Month(), asOf.UTC().Day(), 0, 0, 0, 0, time.UTC)

	months := (asOfDate.Year()-hire.Year())*12 + int(asOfDate.Month()-hire.Month())
	if asOfDate.Day() < hire.Day() {
		months--
	}

	if months < 0 {
		return 0
	}

	return months
}

// AccrualInput is the accrual run of the leave credits.
type AccrualInput struct {
	OrganizationID string
	Year           int

	Frequency models.AccrualFrequency
	Period    int

	// LeaveType limits the run to one leave type.
	LeaveType string

	// DryRun reads what the run would do without writing it.
	DryRun bool

	Actor AuditActor
}

// AccrualItem is the outcome for one employee.
type AccrualItem struct {
	EmployeeID      string          `json:"employee_id"`
	EmployeeNumber  string          `json:"employee_number"`
	EmployeeName    string          `json:"employee_name"`
	LeaveType       string          `json:"leave_type"`
	TenureMonths    int             `json:"tenure_months"`
	CreditsToAccrue numeric.Decimal `json:"credits_to_accrue"`
	PreviousBalance numeric.Decimal `json:"previous_balance"`
	NewBalance      numeric.Decimal `json:"new_balance"`
	Status          string          `json:"status"`
	Message         string          `json:"message"`
}

// AccrualResult tells what the accrual run did.
type AccrualResult struct {
	Year                int                     `json:"year"`
	Frequency           models.AccrualFrequency `json:"frequency"`
	Period              int                     `json:"period"`
	DryRun              bool                    `json:"dry_run"`
	TotalEmployees      int                     `json:"total_employees"`
	EligibleCount       int                     `json:"eligible_count"`
	ProcessedCount      int                     `json:"processed_count"`
	TotalCreditsAccrued numeric.Decimal         `json:"total_credits_accrued"`
	Items               []AccrualItem           `json:"items"`
}

// RunLeaveAccrual grants the credits the policies grant.
//
// The source reference names the accrual of a period: the same accrual never
// runs twice for the same employee.
func RunLeaveAccrual(ctx context.Context, input AccrualInput) (AccrualResult, error) {
	result := AccrualResult{
		Year:                input.Year,
		Frequency:           input.Frequency,
		Period:              input.Period,
		DryRun:              input.DryRun,
		TotalCreditsAccrued: numeric.FromInt(0),
		Items:               []AccrualItem{},
	}

	asOf, err := accrualPeriod(input.Year, input.Frequency, input.Period)
	if err != nil {
		return result, err
	}

	if input.Year < 1900 || input.Year > 2100 {
		return result, ErrLeavePolicyInvalid
	}

	policies, err := model.Query[models.LeavePolicy]().
		Where("organizationId", "=", input.OrganizationID).
		Where("isActive", "=", true).
		Where("accrualFrequency", "=", input.Frequency).
		Get(ctx)
	if err != nil {
		return result, err
	}

	if leaveType := strings.ToUpper(strings.TrimSpace(input.LeaveType)); leaveType != "" {
		filtered := policies[:0]

		for _, policy := range policies {
			if policy.LeaveType == leaveType {
				filtered = append(filtered, policy)
			}
		}

		policies = filtered
	}

	if len(policies) == 0 {
		return result, ErrLeavePolicyNoPolicies
	}

	employees, err := model.Query[models.Employee]().
		Where("organizationId", "=", input.OrganizationID).
		Where("employmentStatus", "=", "ACTIVE").
		OrderBy("employeeNumber").
		Get(ctx)
	if err != nil {
		return result, err
	}

	result.TotalEmployees = len(employees)

	for _, policy := range policies {
		increment := policy.Increment(input.Frequency)

		periodTag := "ANNUAL"

		switch input.Frequency {
		case models.AccrualMonthly:
			periodTag = "M" + twoDigits(input.Period)
		case models.AccrualQuarterly:
			periodTag = "Q" + twoDigits(input.Period)
		}

		sourceReference := "ACCRUAL-" + itoa(int64(input.Year)) + "-" + periodTag + "-" + policy.LeaveType

		for _, employee := range employees {
			tenure := tenureMonths(employee.HireDate, asOf)

			if tenure < policy.EligibleAfterMonths {
				result.Items = append(result.Items, AccrualItem{
					EmployeeID:      employee.ID,
					EmployeeNumber:  employee.EmployeeNumber,
					EmployeeName:    employee.FullName(),
					LeaveType:       policy.LeaveType,
					TenureMonths:    tenure,
					CreditsToAccrue: numeric.FromInt(0),
					PreviousBalance: numeric.FromInt(0),
					NewBalance:      numeric.FromInt(0),
					Status:          "INELIGIBLE",
					Message:         "The employee has not served the months the policy asks for yet",
				})

				continue
			}

			result.EligibleCount++

			balance, err := model.Query[models.LeaveBalance]().
				Where("employeeId", "=", employee.ID).
				Where("leaveType", "=", policy.LeaveType).
				Where("year", "=", input.Year).
				First(ctx)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return result, err
			}

			found := err == nil

			previousBalance := numeric.FromInt(0)
			if found {
				previousBalance = balance.Balance
			}

			replayed, err := accrualRecorded(ctx, balance, found, sourceReference)
			if err != nil {
				return result, err
			}

			if replayed {
				result.Items = append(result.Items, AccrualItem{
					EmployeeID:      employee.ID,
					EmployeeNumber:  employee.EmployeeNumber,
					EmployeeName:    employee.FullName(),
					LeaveType:       policy.LeaveType,
					TenureMonths:    tenure,
					CreditsToAccrue: numeric.FromInt(0),
					PreviousBalance: previousBalance,
					NewBalance:      previousBalance,
					Status:          "ALREADY_ACCRUED",
					Message:         "The accrual of this period was already recorded",
				})

				continue
			}

			newBalance := previousBalance.Add(increment).Round(2)

			if !input.DryRun {
				reason := string(policy.AccrualFrequency) + " leave accrual for " + policy.LeaveType + " (" + itoa(int64(input.Year)) + " " + periodTag + ")"

				if _, _, _, err := addLeaveCredits(ctx, addLeaveCreditsInput{
					EmployeeID:      employee.ID,
					LeaveType:       policy.LeaveType,
					Year:            input.Year,
					Increment:       increment,
					Kind:            "ACCRUAL",
					SourceReference: sourceReference,
					Reason:          reason,
					ActorID:         input.Actor.UserID,
				}); err != nil {
					return result, err
				}
			}

			result.ProcessedCount++
			result.TotalCreditsAccrued = result.TotalCreditsAccrued.Add(increment).Round(2)

			message := "The credits were granted"
			if input.DryRun {
				message = "The run would grant the credits"
			}

			result.Items = append(result.Items, AccrualItem{
				EmployeeID:      employee.ID,
				EmployeeNumber:  employee.EmployeeNumber,
				EmployeeName:    employee.FullName(),
				LeaveType:       policy.LeaveType,
				TenureMonths:    tenure,
				CreditsToAccrue: increment,
				PreviousBalance: previousBalance,
				NewBalance:      newBalance,
				Status:          "ACCRUED",
				Message:         message,
			})
		}
	}

	return result, nil
}

// accrualRecorded reports whether the accrual of the period was already
// recorded for the balance.
func accrualRecorded(ctx context.Context, balance models.LeaveBalance, found bool, sourceReference string) (bool, error) {
	if !found {
		return false, nil
	}

	change, err := model.Query[models.LeaveCreditChange]().
		Where("balanceId", "=", balance.ID).
		Where("sourceReference", "=", sourceReference).
		First(ctx)
	if err == nil {
		_ = change

		return true, nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	return false, err
}

// CarryoverInput is the carryover run of the leave credits.
type CarryoverInput struct {
	OrganizationID string
	FromYear       int
	ToYear         int

	// LeaveType limits the run to one leave type.
	LeaveType string

	// DryRun reads what the run would do without writing it.
	DryRun bool

	Actor AuditActor
}

// CarryoverItem is the outcome for one employee.
type CarryoverItem struct {
	EmployeeID          string          `json:"employee_id"`
	EmployeeNumber      string          `json:"employee_number"`
	EmployeeName        string          `json:"employee_name"`
	LeaveType           string          `json:"leave_type"`
	UnusedFromPriorYear numeric.Decimal `json:"unused_from_prior_year"`
	CarriedOver         numeric.Decimal `json:"carried_over"`
	PreviousBalance     numeric.Decimal `json:"previous_balance"`
	NewBalance          numeric.Decimal `json:"new_balance"`
	Status              string          `json:"status"`
	Message             string          `json:"message"`
}

// CarryoverResult tells what the carryover run did.
type CarryoverResult struct {
	FromYear                int             `json:"from_year"`
	ToYear                  int             `json:"to_year"`
	DryRun                  bool            `json:"dry_run"`
	TotalEvaluated          int             `json:"total_evaluated"`
	ProcessedCount          int             `json:"processed_count"`
	TotalCreditsCarriedOver numeric.Decimal `json:"total_credits_carried_over"`
	Items                   []CarryoverItem `json:"items"`
}

// RunLeaveCarryover moves the unused credits of a year to the year that
// follows.
//
// The source reference names the carryover: the same carryover never runs
// twice for the same employee.
func RunLeaveCarryover(ctx context.Context, input CarryoverInput) (CarryoverResult, error) {
	result := CarryoverResult{
		FromYear:                input.FromYear,
		ToYear:                  input.ToYear,
		DryRun:                  input.DryRun,
		TotalCreditsCarriedOver: numeric.FromInt(0),
		Items:                   []CarryoverItem{},
	}

	if input.ToYear != input.FromYear+1 {
		return result, ErrLeavePolicyCarryoverYear
	}

	policies, err := model.Query[models.LeavePolicy]().
		Where("organizationId", "=", input.OrganizationID).
		Where("isActive", "=", true).
		WhereIn("carryoverPolicy", []models.CarryoverPolicy{models.CarryoverCapped, models.CarryoverUnlimited}).
		Get(ctx)
	if err != nil {
		return result, err
	}

	if leaveType := strings.ToUpper(strings.TrimSpace(input.LeaveType)); leaveType != "" {
		filtered := policies[:0]

		for _, policy := range policies {
			if policy.LeaveType == leaveType {
				filtered = append(filtered, policy)
			}
		}

		policies = filtered
	}

	if len(policies) == 0 {
		return result, ErrLeavePolicyNoPolicies
	}

	for _, policy := range policies {
		balances, err := model.Query[models.LeaveBalance]().
			WhereIn("employeeId", model.Query[models.Employee]().
				Where("organizationId", "=", input.OrganizationID).
				Where("employmentStatus", "=", "ACTIVE").
				Select("id")).
			Where("leaveType", "=", policy.LeaveType).
			Where("year", "=", input.FromYear).
			OrderBy("employeeId").
			Get(ctx)
		if err != nil {
			return result, err
		}

		result.TotalEvaluated += len(balances)

		sourceReference := "CARRYOVER-" + itoa(int64(input.FromYear)) + "-TO-" + itoa(int64(input.ToYear)) + "-" + policy.LeaveType

		for _, prior := range balances {
			employee, err := model.Query[models.Employee]().
				Where("id", "=", prior.EmployeeID).
				First(ctx)
			if err != nil {
				return result, err
			}

			unused := prior.Balance

			if unused.Sign() <= 0 {
				result.Items = append(result.Items, CarryoverItem{
					EmployeeID:          employee.ID,
					EmployeeNumber:      employee.EmployeeNumber,
					EmployeeName:        employee.FullName(),
					LeaveType:           policy.LeaveType,
					UnusedFromPriorYear: unused,
					CarriedOver:         numeric.FromInt(0),
					PreviousBalance:     numeric.FromInt(0),
					NewBalance:          numeric.FromInt(0),
					Status:              "ZERO_BALANCE",
					Message:             "No remaining unused balance to carry over",
				})

				continue
			}

			carried := unused
			if policy.CarryoverPolicy == models.CarryoverCapped && policy.MaxCarryoverDays != nil {
				if policy.MaxCarryoverDays.Cmp(unused) < 0 {
					carried = *policy.MaxCarryoverDays
				}
			}

			carried = carried.Round(2)

			target, err := model.Query[models.LeaveBalance]().
				Where("employeeId", "=", employee.ID).
				Where("leaveType", "=", policy.LeaveType).
				Where("year", "=", input.ToYear).
				First(ctx)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return result, err
			}

			found := err == nil

			previousBalance := numeric.FromInt(0)
			if found {
				previousBalance = target.Balance
			}

			replayed, err := accrualRecorded(ctx, target, found, sourceReference)
			if err != nil {
				return result, err
			}

			if replayed {
				result.Items = append(result.Items, CarryoverItem{
					EmployeeID:          employee.ID,
					EmployeeNumber:      employee.EmployeeNumber,
					EmployeeName:        employee.FullName(),
					LeaveType:           policy.LeaveType,
					UnusedFromPriorYear: unused,
					CarriedOver:         numeric.FromInt(0),
					PreviousBalance:     previousBalance,
					NewBalance:          previousBalance,
					Status:              "ALREADY_PROCESSED",
					Message:             "The carryover of this year was already processed",
				})

				continue
			}

			newBalance := previousBalance.Add(carried).Round(2)

			if !input.DryRun {
				reason := "Carried over " + carried.String() + " day(s) unused from " + itoa(int64(input.FromYear)) + " (policy: " + string(policy.CarryoverPolicy) + ")"

				if _, _, _, err := addLeaveCredits(ctx, addLeaveCreditsInput{
					EmployeeID:      employee.ID,
					LeaveType:       policy.LeaveType,
					Year:            input.ToYear,
					Increment:       carried,
					Kind:            "CARRYOVER",
					SourceReference: sourceReference,
					Reason:          reason,
					ActorID:         input.Actor.UserID,
				}); err != nil {
					return result, err
				}
			}

			result.ProcessedCount++
			result.TotalCreditsCarriedOver = result.TotalCreditsCarriedOver.Add(carried).Round(2)

			message := "The credits were carried over"
			if input.DryRun {
				message = "The run would carry the credits over"
			}

			result.Items = append(result.Items, CarryoverItem{
				EmployeeID:          employee.ID,
				EmployeeNumber:      employee.EmployeeNumber,
				EmployeeName:        employee.FullName(),
				LeaveType:           policy.LeaveType,
				UnusedFromPriorYear: unused,
				CarriedOver:         carried,
				PreviousBalance:     previousBalance,
				NewBalance:          newBalance,
				Status:              "CARRIED_OVER",
				Message:             message,
			})
		}
	}

	return result, nil
}

// addLeaveCreditsInput is the grant of credits to the balance of an employee.
type addLeaveCreditsInput struct {
	EmployeeID      string
	LeaveType       string
	Year            int
	Increment       numeric.Decimal
	Kind            string
	SourceReference string
	Reason          string
	ActorID         string
}

// addLeaveCredits grants the credits to the balance of an employee and
// attests the grant. The balance and the attestation commit together.
func addLeaveCredits(ctx context.Context, input addLeaveCreditsInput) (models.LeaveBalance, models.LeaveCreditChange, bool, error) {
	var (
		balance  models.LeaveBalance
		change   models.LeaveCreditChange
		replayed bool
	)

	err := Serializable(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.LeaveBalance]().
			Where("employeeId", "=", input.EmployeeID).
			Where("leaveType", "=", input.LeaveType).
			Where("year", "=", input.Year).
			First(ctx)

		found := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if found {
			existing, err := model.Query[models.LeaveCreditChange]().
				Where("balanceId", "=", current.ID).
				Where("sourceReference", "=", input.SourceReference).
				First(ctx)
			if err == nil {
				balance = current
				change = existing
				replayed = true

				return nil
			}

			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}

		if found {
			total := current.TotalCredits.Add(input.Increment)
			available := current.Balance.Add(input.Increment)

			updated, err := db.Table("LeaveBalance").
				Where("id", "=", current.ID).
				Where("revision", "=", current.Revision).
				Update(ctx, db.Values{
					"totalCredits": total,
					"balance":      available,
					"revision":     current.Revision + 1,
				})
			if err != nil {
				return err
			}

			if updated != 1 {
				return ErrLeaveCreditConflict
			}

			balance, err = model.Query[models.LeaveBalance]().
				Where("id", "=", current.ID).
				First(ctx)
			if err != nil {
				return err
			}
		} else {
			balance = models.LeaveBalance{
				ID:           models.NewID(),
				EmployeeID:   input.EmployeeID,
				LeaveType:    input.LeaveType,
				TotalCredits: input.Increment,
				UsedCredits:  numeric.FromInt(0),
				Balance:      input.Increment,
				Revision:     1,
				Year:         input.Year,
			}

			if err := model.Create(ctx, &balance); err != nil {
				return err
			}
		}

		change = models.LeaveCreditChange{
			ID:               models.NewID(),
			BalanceID:        balance.ID,
			Kind:             input.Kind,
			TotalCredits:     balance.TotalCredits,
			UsedCredits:      balance.UsedCredits,
			AvailableBalance: balance.Balance,
			Revision:         balance.Revision,
			ActorID:          input.ActorID,
			SourceReference:  input.SourceReference,
			Reason:           input.Reason,
		}

		if found {
			previousTotal := current.TotalCredits
			previousBalance := current.Balance
			previousRevision := current.Revision

			change.PreviousTotalCredits = &previousTotal
			change.PreviousBalance = &previousBalance
			change.PreviousRevision = &previousRevision
		}

		if err := model.Create(ctx, &change); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return models.LeaveBalance{}, models.LeaveCreditChange{}, false, err
	}

	return balance, change, replayed, nil
}

// itoa writes the number as text.
func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}

// twoDigits writes the period of the accrual with two digits.
func twoDigits(value int) string {
	if value < 10 {
		return "0" + strconv.Itoa(value)
	}

	return strconv.Itoa(value)
}
