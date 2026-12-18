package leaves

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// CreditInput is the allocation or the adjustment of the leave credits of an
// employee.
type CreditInput struct {
	OperationID string `json:"operation_id"`
	EmployeeID  string `json:"employee_id"`
	LeaveType   string `json:"leave_type"`
	Year        string `json:"year"`

	TotalCredits string `json:"total_credits"`

	// ExpectedRevision is the revision of the balance that was read. It is
	// empty when the balance does not exist yet.
	ExpectedRevision string `json:"expected_revision"`

	SourceReference string `json:"source_reference"`
	Reason          string `json:"reason"`
}

// Rules validates the allocation of the leave credits.
func (c CreditInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.OperationID, rule.Required),
		rule.Field(&c.EmployeeID, rule.Required),
		rule.Field(&c.LeaveType, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&c.Year, rule.Required, rule.Regex("^[0-9]{4}$")),
		rule.Field(&c.TotalCredits, rule.Required, rule.Regex("^[0-9]{1,3}(\\.[05])?$")),
		rule.Field(&c.SourceReference, rule.Required, rule.Min(3), rule.Max(200)),
		rule.Field(&c.Reason, rule.Required, rule.Min(10), rule.Max(500)),
	)
}

// Allocate writes the leave credits of an employee.
//
// The operation names the allocation: the same name never allocates twice,
// and the balance is written with its revision, so two allocations of the
// same balance never both write.
func Allocate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
		return web.Fail(err)
	}

	var input CreditInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	year, err := strconv.Atoi(strings.TrimSpace(input.Year))
	if err != nil {
		return web.Invalid("year", "The year must be a year of the calendar.")
	}

	total, err := numeric.Parse(strings.TrimSpace(input.TotalCredits))
	if err != nil {
		return web.Invalid("total_credits", "The credits must be a whole or a half day.")
	}

	var expected *int
	if strings.TrimSpace(input.ExpectedRevision) != "" {
		revision, err := strconv.Atoi(strings.TrimSpace(input.ExpectedRevision))
		if err != nil || revision < 0 {
			return web.Invalid("expected_revision", "The revision must be the revision that was read.")
		}

		expected = &revision
	}

	_, err = services.SetLeaveCredits(r.Context(), services.LeaveCreditInput{
		OrganizationID:   user.OrganizationID,
		OperationID:      input.OperationID,
		EmployeeID:       input.EmployeeID,
		LeaveType:        strings.TrimSpace(input.LeaveType),
		Year:             year,
		TotalCredits:     total,
		ExpectedRevision: expected,
		SourceReference:  strings.TrimSpace(input.SourceReference),
		Reason:           strings.TrimSpace(input.Reason),
		Actor:            services.Actor(user, r),
		ActorEmployeeID:  employeeIDOf(user),
	})
	if err != nil {
		return failCredits(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The leave credits were written.",
	})

	return web.Redirect("/leaves/balances?employee_id=" + input.EmployeeID + "&year=" + strconv.Itoa(year))
}

// Changes lists the attestations of the leave credits of an employee.
func Changes(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	employeeID := r.URL.Query().Get("employee_id")
	if employeeID == "" {
		return web.Invalid("employee_id", "The employee must be named.")
	}

	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1900 || year > 2100 {
		return web.Invalid("year", "The year must be between 1900 and 2100.")
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	if err := auth.Authorize(r, policies.ViewLeaveRecord(&employee)); err != nil {
		return web.Fail(err)
	}

	changes, err := services.LeaveCreditChanges(r.Context(), user.OrganizationID, employeeID, year)
	if err != nil {
		return failCredits(r, err)
	}

	return inertia.Render("Leaves/CreditChanges", inertia.Props{
		"changes": changes,
		"year":    year,
	})
}

// employeeIDOf reads the employee record of the actor.
func employeeIDOf(user *models.User) string {
	if user.EmployeeID == nil {
		return ""
	}

	return *user.EmployeeID
}

// failCredits turns the errors of the leave credits into the response the
// browser deserves.
func failCredits(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrLeaveCreditNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrLeaveCreditConflict),
		errors.Is(err, services.ErrLeaveCreditAlias):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrLeaveCreditSelf):
		return web.Fail(auth.Deny(err.Error()))
	case errors.Is(err, services.ErrLeaveCreditInput),
		errors.Is(err, services.ErrLeaveCreditReference),
		errors.Is(err, services.ErrLeaveCreditType),
		errors.Is(err, services.ErrLeaveCreditUsage),
		errors.Is(err, services.ErrLeaveCreditInconsistent):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
