package leaves

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// PolicyInput is the policy of a leave type.
type PolicyInput struct {
	LeaveType           string `json:"leave_type"`
	AnnualCredits       string `json:"annual_credits"`
	AccrualFrequency    string `json:"accrual_frequency"`
	CarryoverPolicy     string `json:"carryover_policy"`
	MaxCarryoverDays    string `json:"max_carryover_days"`
	EligibleAfterMonths string `json:"eligible_after_months"`
	IsActive            string `json:"is_active"`
}

// Rules validates the policy of a leave type.
func (p PolicyInput) Rules() validation.Rules {
	return validation.For(&p,
		rule.Field(&p.LeaveType, rule.Required, rule.Max(50)),
		rule.Field(&p.AnnualCredits, rule.Required, rule.Regex("^[0-9]{1,3}(\\.[05])?$")),
		rule.Field(&p.AccrualFrequency, rule.Required, rule.In("MONTHLY", "QUARTERLY", "ANNUAL")),
		rule.Field(&p.CarryoverPolicy, rule.Required, rule.In("NO_CARRYOVER", "CAPPED", "UNLIMITED")),
		rule.Field(&p.MaxCarryoverDays, rule.Regex("^[0-9]{1,3}(\\.[05])?$")),
		rule.Field(&p.EligibleAfterMonths, rule.Regex("^[0-9]{1,3}$")),
	)
}

// PolicyUpdateInput is the change of the policy of a leave type.
type PolicyUpdateInput struct {
	AnnualCredits       string `json:"annual_credits"`
	AccrualFrequency    string `json:"accrual_frequency"`
	CarryoverPolicy     string `json:"carryover_policy"`
	MaxCarryoverDays    string `json:"max_carryover_days"`
	EligibleAfterMonths string `json:"eligible_after_months"`
	IsActive            string `json:"is_active"`
}

// Rules validates the change of the policy of a leave type.
func (p PolicyUpdateInput) Rules() validation.Rules {
	return validation.For(&p,
		rule.Field(&p.AnnualCredits, rule.Regex("^[0-9]{1,3}(\\.[05])?$")),
		rule.Field(&p.AccrualFrequency, rule.In("MONTHLY", "QUARTERLY", "ANNUAL")),
		rule.Field(&p.CarryoverPolicy, rule.In("NO_CARRYOVER", "CAPPED", "UNLIMITED")),
		rule.Field(&p.MaxCarryoverDays, rule.Regex("^[0-9]{1,3}(\\.[05])?$")),
		rule.Field(&p.EligibleAfterMonths, rule.Regex("^[0-9]{1,3}$")),
	)
}

// AccrualInput is the accrual run of the leave credits.
type AccrualInput struct {
	Year      string `json:"year"`
	Frequency string `json:"frequency"`
	Period    string `json:"period"`
	LeaveType string `json:"leave_type"`
	DryRun    string `json:"dry_run"`
}

// Rules validates the accrual run.
func (a AccrualInput) Rules() validation.Rules {
	return validation.For(&a,
		rule.Field(&a.Year, rule.Required, rule.Regex("^[0-9]{4}$")),
		rule.Field(&a.Frequency, rule.Required, rule.In("MONTHLY", "QUARTERLY", "ANNUAL")),
		rule.Field(&a.Period, rule.Required, rule.Regex("^[0-9]{1,2}$")),
		rule.Field(&a.LeaveType, rule.Max(50)),
	)
}

// CarryoverInput is the carryover run of the leave credits.
type CarryoverInput struct {
	FromYear  string `json:"from_year"`
	ToYear    string `json:"to_year"`
	LeaveType string `json:"leave_type"`
	DryRun    string `json:"dry_run"`
}

// Rules validates the carryover run.
func (c CarryoverInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.FromYear, rule.Required, rule.Regex("^[0-9]{4}$")),
		rule.Field(&c.ToYear, rule.Required, rule.Regex("^[0-9]{4}$")),
		rule.Field(&c.LeaveType, rule.Max(50)),
	)
}

// Policies reads the policies of the organization.
func Policies(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	policies, err := services.ListLeavePolicies(r.Context(), user.OrganizationID, r.URL.Query().Get("include_inactive") == "1")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Leaves/Policies", inertia.Props{
		"policies":   policies,
		"can_manage": user.Role.IsIn(models.HRRoles),
	})
}

// CreatePolicy writes the policy of a leave type.
func CreatePolicy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
		return web.Fail(err)
	}

	var input PolicyInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	annualCredits, err := numeric.Parse(strings.TrimSpace(input.AnnualCredits))
	if err != nil {
		return web.Invalid("annual_credits", "The annual credits must be a whole or a half day.")
	}

	var maxCarryoverDays *numeric.Decimal
	if strings.TrimSpace(input.MaxCarryoverDays) != "" {
		parsed, err := numeric.Parse(strings.TrimSpace(input.MaxCarryoverDays))
		if err != nil {
			return web.Invalid("max_carryover_days", "The maximum carryover must be a whole or a half day.")
		}

		maxCarryoverDays = &parsed
	}

	eligibleAfterMonths := 6
	if strings.TrimSpace(input.EligibleAfterMonths) != "" {
		eligibleAfterMonths, err = strconv.Atoi(strings.TrimSpace(input.EligibleAfterMonths))
		if err != nil {
			return web.Invalid("eligible_after_months", "The eligibility must be a number of months.")
		}
	}

	_, err = services.CreateLeavePolicy(r.Context(), services.LeavePolicyInput{
		OrganizationID:      user.OrganizationID,
		LeaveType:           input.LeaveType,
		AnnualCredits:       annualCredits,
		AccrualFrequency:    models.AccrualFrequency(input.AccrualFrequency),
		CarryoverPolicy:     models.CarryoverPolicy(input.CarryoverPolicy),
		MaxCarryoverDays:    maxCarryoverDays,
		EligibleAfterMonths: eligibleAfterMonths,
		IsActive:            input.IsActive != "0",
		Actor:               services.Actor(user, r),
	})
	if err != nil {
		return failPolicies(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The leave policy was written.",
	})

	return web.Redirect("/leaves/policies")
}

// UpdatePolicy changes the policy of a leave type.
func UpdatePolicy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
		return web.Fail(err)
	}

	var input PolicyUpdateInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	update := services.LeavePolicyUpdateInput{
		OrganizationID: user.OrganizationID,
		Actor:          services.Actor(user, r),
	}

	if strings.TrimSpace(input.AnnualCredits) != "" {
		annualCredits, err := numeric.Parse(strings.TrimSpace(input.AnnualCredits))
		if err != nil {
			return web.Invalid("annual_credits", "The annual credits must be a whole or a half day.")
		}

		update.AnnualCredits = &annualCredits
	}

	if strings.TrimSpace(input.AccrualFrequency) != "" {
		frequency := models.AccrualFrequency(input.AccrualFrequency)
		update.AccrualFrequency = &frequency
	}

	if strings.TrimSpace(input.CarryoverPolicy) != "" {
		carryover := models.CarryoverPolicy(input.CarryoverPolicy)
		update.CarryoverPolicy = &carryover
	}

	if strings.TrimSpace(input.MaxCarryoverDays) != "" {
		parsed, err := numeric.Parse(strings.TrimSpace(input.MaxCarryoverDays))
		if err != nil {
			return web.Invalid("max_carryover_days", "The maximum carryover must be a whole or a half day.")
		}

		update.MaxCarryoverDays = &parsed
	} else if update.CarryoverPolicy != nil && *update.CarryoverPolicy != models.CarryoverCapped {
		update.ClearMaxCarryoverDays = true
	}

	if strings.TrimSpace(input.EligibleAfterMonths) != "" {
		eligible, err := strconv.Atoi(strings.TrimSpace(input.EligibleAfterMonths))
		if err != nil {
			return web.Invalid("eligible_after_months", "The eligibility must be a number of months.")
		}

		update.EligibleAfterMonths = &eligible
	}

	if strings.TrimSpace(input.IsActive) != "" {
		active := input.IsActive != "0"
		update.IsActive = &active
	}

	_, err := services.UpdateLeavePolicy(r.Context(), r.PathValue("policy"), update)
	if err != nil {
		return failPolicies(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The leave policy was changed.",
	})

	return web.Redirect("/leaves/policies")
}

// DeletePolicy removes the policy of a leave type. The balances of the
// employees stay: they are the credits they earned, not the rule that
// granted them.
func DeletePolicy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
		return web.Fail(err)
	}

	if err := services.DeleteLeavePolicy(r.Context(), r.PathValue("policy"), user.OrganizationID, services.Actor(user, r)); err != nil {
		return failPolicies(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The leave policy was removed.",
	})

	return web.Redirect("/leaves/policies")
}

// Accrual grants the credits the policies grant.
func Accrual(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
		return web.Fail(err)
	}

	var input AccrualInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	year, err := strconv.Atoi(strings.TrimSpace(input.Year))
	if err != nil {
		return web.Invalid("year", "The year must be a year of the calendar.")
	}

	period, err := strconv.Atoi(strings.TrimSpace(input.Period))
	if err != nil {
		return web.Invalid("period", "The period must be a number.")
	}

	result, err := services.RunLeaveAccrual(r.Context(), services.AccrualInput{
		OrganizationID: user.OrganizationID,
		Year:           year,
		Frequency:      models.AccrualFrequency(input.Frequency),
		Period:         period,
		LeaveType:      input.LeaveType,
		DryRun:         input.DryRun == "1",
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return failPolicies(r, err)
	}

	return inertia.Render("Leaves/Accrual", inertia.Props{
		"result": result,
	})
}

// Carryover moves the unused credits of a year to the year that follows.
func Carryover(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
		return web.Fail(err)
	}

	var input CarryoverInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	fromYear, err := strconv.Atoi(strings.TrimSpace(input.FromYear))
	if err != nil {
		return web.Invalid("from_year", "The year must be a year of the calendar.")
	}

	toYear, err := strconv.Atoi(strings.TrimSpace(input.ToYear))
	if err != nil {
		return web.Invalid("to_year", "The year must be a year of the calendar.")
	}

	result, err := services.RunLeaveCarryover(r.Context(), services.CarryoverInput{
		OrganizationID: user.OrganizationID,
		FromYear:       fromYear,
		ToYear:         toYear,
		LeaveType:      input.LeaveType,
		DryRun:         input.DryRun == "1",
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return failPolicies(r, err)
	}

	return inertia.Render("Leaves/Carryover", inertia.Props{
		"result": result,
	})
}

// failPolicies turns the errors of the leave policies into the response the
// browser deserves.
func failPolicies(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrLeavePolicyNotFound),
		errors.Is(err, services.ErrLeavePolicyNoPolicies):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrLeavePolicyExists):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrLeavePolicyInvalid),
		errors.Is(err, services.ErrLeavePolicyPeriod),
		errors.Is(err, services.ErrLeavePolicyCarryoverYear):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
