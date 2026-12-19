package users

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// CreateUserInput is the form that creates an account.
type CreateUserInput struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Role       string `json:"role"`
	EmployeeID string `json:"employee_id"`
}

// Rules validates the new account. The password holds at least the twelve
// characters the former system required.
func (c CreateUserInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.Name, rule.Required, rule.Min(1), rule.Max(200)),
		rule.Field(&c.Email, rule.Required, rule.Email, rule.Max(320)),
		rule.Field(&c.Password, rule.Required, rule.Min(12), rule.Max(1024)),
		rule.Field(&c.Role, rule.Required, rule.In(
			"SUPER_ADMIN", "HR_ADMIN", "PAYROLL_SPECIALIST", "DEPARTMENT_MANAGER", "EMPLOYEE",
		)),
	)
}

// UpdateAccessInput is the form that changes the role and the activity.
type UpdateAccessInput struct {
	Role     string `json:"role"`
	IsActive string `json:"is_active"`
}

// Rules validates the access change.
func (u UpdateAccessInput) Rules() validation.Rules {
	return validation.For(&u,
		rule.Field(&u.Role, rule.Required, rule.In(
			"SUPER_ADMIN", "HR_ADMIN", "PAYROLL_SPECIALIST", "DEPARTMENT_MANAGER", "EMPLOYEE",
		)),
	)
}

// LinkEmployeeInput is the form that links an account to an employee record.
// An empty employee unlinks the account.
type LinkEmployeeInput struct {
	EmployeeID string `json:"employee_id"`
}

// Index renders the accounts of the organization.
func Index(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	list, err := services.ListUsers(r.Context(), actor.OrganizationID)
	if err != nil {
		return web.Fail(err)
	}

	employees, err := model.Query[models.Employee]().
		Where("organizationId", "=", actor.OrganizationID).
		OrderBy("employeeNumber").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	// The link needs only the identity of each employee, never the personal or
	// the banking details the employee record carries.
	options := make([]map[string]any, 0, len(employees))
	for _, employee := range employees {
		options = append(options, map[string]any{
			"id":              employee.ID,
			"employee_number": employee.EmployeeNumber,
			"name":            employee.FullName(),
		})
	}

	return inertia.Render("Users/Index", inertia.Props{
		"users":     list,
		"employees": options,
		"actor": map[string]any{
			"id":   actor.ID,
			"role": string(actor.Role),
		},
	})
}

// Create stores a new account.
func Create(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	var input CreateUserInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	_, err := services.CreateUser(r.Context(), services.CreateUserInput{
		OrganizationID: actor.OrganizationID,
		EmployeeID:     chosenEmployee(input.EmployeeID),
		Name:           input.Name,
		Email:          input.Email,
		Password:       input.Password,
		Role:           models.Role(input.Role),
		ActorRole:      actor.Role,
		Actor:          services.Actor(actor, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.RedirectRoute("users.index")
}

// UpdateAccess changes the role and the activity of an account.
func UpdateAccess(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	var input UpdateAccessInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	_, err := services.UpdateUserAccess(r.Context(), services.UpdateUserAccessInput{
		OrganizationID: actor.OrganizationID,
		UserID:         r.PathValue("user"),
		Role:           models.Role(input.Role),
		IsActive:       input.IsActive == "true",
		ActorRole:      actor.Role,
		ActorUserID:    actor.ID,
		Actor:          services.Actor(actor, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.RedirectRoute("users.index")
}

// LinkEmployee links an account to an employee record, or unlinks it.
func LinkEmployee(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	var input LinkEmployeeInput
	if err := r.BindInto(&input); err != nil {
		return web.Fail(err)
	}

	_, err := services.LinkEmployee(r.Context(), services.LinkEmployeeInput{
		OrganizationID: actor.OrganizationID,
		UserID:         r.PathValue("user"),
		EmployeeID:     chosenEmployee(input.EmployeeID),
		Actor:          services.Actor(actor, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.RedirectRoute("users.index")
}

// unlinkValue is the value the employee picker sends for "not linked". The
// picker cannot offer an empty choice, so the empty link travels under this
// name and is read back as no employee.
const unlinkValue = "none"

// chosenEmployee reads the employee the form chose: the sentinel unlinks, and
// any other value is the employee to link.
func chosenEmployee(value string) string {
	if value == unlinkValue {
		return ""
	}

	return value
}

// fail turns the errors of the user service into the response the browser
// deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrUserNotFound),
		errors.Is(err, services.ErrUserEmployeeNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrUserEmailExists),
		errors.Is(err, services.ErrUserEmployeeLinked):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrUserSuperAdmin):
		return web.Fail(auth.Deny("Only a super administrator may manage this role."))
	case errors.Is(err, services.ErrUserSelfAccess):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
