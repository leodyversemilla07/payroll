package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// The failures of the user management.
var (
	// ErrUserNotFound means the account does not exist in the organization.
	ErrUserNotFound = errors.New("users: the account was not found")

	// ErrUserEmployeeNotFound means the employee does not exist in the organization.
	ErrUserEmployeeNotFound = errors.New("users: the employee was not found")

	// ErrUserEmailExists means an account already holds this email. The email
	// is the sign-in identity, so one address belongs to one account.
	ErrUserEmailExists = errors.New("users: an account already holds this email")

	// ErrUserEmployeeLinked means the employee is already linked to another
	// account. One employee record belongs to one account.
	ErrUserEmployeeLinked = errors.New("users: the employee is already linked to another account")

	// ErrUserSuperAdmin means only a super administrator may manage the
	// super administrator role.
	ErrUserSuperAdmin = errors.New("users: only a super administrator may manage this role")

	// ErrUserSelfAccess means an account cannot change its own access, so a
	// person cannot lock themselves out or promote themselves by accident.
	ErrUserSelfAccess = errors.New("users: an account cannot change its own access")
)

// ListUsers returns the accounts of the organization, ordered by name.
//
// The sensitive fields of an account — the password hash, the MFA secret, and
// the backup codes — are never serialized, so the list is safe to render.
func ListUsers(ctx context.Context, organizationID string) ([]models.User, error) {
	return model.Query[models.User]().
		Where("organizationId", "=", organizationID).
		OrderBy("name").
		Get(ctx)
}

// CreateUserInput is the account that HR is about to create.
type CreateUserInput struct {
	// OrganizationID is the employer the account belongs to.
	OrganizationID string

	// EmployeeID is the employee record to link to the account, when there is
	// one.
	EmployeeID string

	// Name is the name of the account holder.
	Name string

	// Email is the sign-in address of the account.
	Email string

	// Password is the initial password. It is hashed before it is stored.
	Password string

	// Role is the role of the new account.
	Role models.Role

	// ActorRole is the role of the user who creates the account.
	ActorRole models.Role

	// Actor is the user who creates the account, for the audit entry.
	Actor AuditActor
}

// CreateUser creates a portal account.
//
// The password is hashed before it is stored and the email is unique. Only a
// super administrator may create another super administrator.
func CreateUser(ctx context.Context, input CreateUserInput) (models.User, error) {
	var user models.User

	err := Serializable(ctx, func(ctx context.Context) error {
		if input.Role == models.RoleSuperAdmin && input.ActorRole != models.RoleSuperAdmin {
			return ErrUserSuperAdmin
		}

		if input.EmployeeID != "" {
			if err := assertUserEmployee(ctx, input.EmployeeID, input.OrganizationID); err != nil {
				return err
			}

			if err := assertEmployeeUnlinked(ctx, input.EmployeeID, input.OrganizationID, ""); err != nil {
				return err
			}
		}

		email := models.NormalizeEmail(input.Email)

		if _, err := model.Query[models.User]().Where("email", "=", email).First(ctx); err == nil {
			return ErrUserEmailExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		var employeeID *string
		if trimmed := strings.TrimSpace(input.EmployeeID); trimmed != "" {
			employeeID = &trimmed
		}

		hash, err := HashPassword(ctx, input.Password)
		if err != nil {
			return err
		}

		user = models.User{
			ID:             models.NewID(),
			OrganizationID: input.OrganizationID,
			EmployeeID:     employeeID,
			Name:           strings.TrimSpace(input.Name),
			Email:          email,
			PasswordHash:   hash,
			Role:           input.Role,
			IsActive:       true,
			MFABackupCodes: []string{},
		}

		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrUserEmailExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "User",
			EntityID:   user.ID,
			NewValue: map[string]any{
				"email": user.Email,
				"role":  string(user.Role),
			},
		})
	})

	return user, err
}

// UpdateUserAccessInput changes the role and the activity of an account.
type UpdateUserAccessInput struct {
	// OrganizationID is the employer the account belongs to.
	OrganizationID string

	// UserID is the account to change.
	UserID string

	// Role is the new role of the account.
	Role models.Role

	// IsActive reports whether the account may sign in afterwards.
	IsActive bool

	// ActorRole is the role of the user who changes the access.
	ActorRole models.Role

	// ActorUserID is the account of the user who changes the access.
	ActorUserID string

	// Actor is the user who changes the access, for the audit entry.
	Actor AuditActor
}

// UpdateUserAccess changes the role and the activity of an account.
//
// The sessions of the account end with its access: a demoted or deactivated
// account must not keep working on a session it already holds. An account
// cannot change its own access, and only a super administrator may touch the
// super administrator role.
func UpdateUserAccess(ctx context.Context, input UpdateUserAccessInput) (models.User, error) {
	var user models.User

	err := Serializable(ctx, func(ctx context.Context) error {
		if input.UserID == input.ActorUserID {
			return ErrUserSelfAccess
		}

		target, err := model.Query[models.User]().
			Where("id", "=", input.UserID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}

			return err
		}

		if input.ActorRole != models.RoleSuperAdmin &&
			(target.Role == models.RoleSuperAdmin || input.Role == models.RoleSuperAdmin) {
			return ErrUserSuperAdmin
		}

		if _, err := db.Table("sessions").
			Where("user_id", "=", target.ID).
			Delete(ctx); err != nil {
			return err
		}

		updated, err := db.Table("User").
			Where("id", "=", target.ID).
			Update(ctx, db.Values{
				"role":      input.Role,
				"isActive":  input.IsActive,
				"updatedAt": date.Now(ctx),
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrUserNotFound
		}

		previous := map[string]any{
			"role":     string(target.Role),
			"isActive": target.IsActive,
		}

		target.Role = input.Role
		target.IsActive = input.IsActive
		user = target

		return Record(ctx, input.Actor, AuditEntry{
			Action:        "UPDATE",
			EntityType:    "User",
			EntityID:      target.ID,
			PreviousValue: previous,
			NewValue: map[string]any{
				"role":     string(input.Role),
				"isActive": input.IsActive,
			},
		})
	})

	return user, err
}

// LinkEmployeeInput links an account to an employee record, or unlinks it when
// the employee is empty.
type LinkEmployeeInput struct {
	// OrganizationID is the employer the account belongs to.
	OrganizationID string

	// UserID is the account to link.
	UserID string

	// EmployeeID is the employee record to link; empty unlinks the account.
	EmployeeID string

	// Actor is the user who links the account, for the audit entry.
	Actor AuditActor
}

// LinkEmployee links an account to an employee record, or unlinks it.
//
// One employee record belongs to one account, so an employee already linked to
// another account is refused. The link decides which employee the account acts
// for — its leave, its payslips, its loans — so it is a decision about identity,
// never a formality.
func LinkEmployee(ctx context.Context, input LinkEmployeeInput) (models.User, error) {
	var user models.User

	err := Serializable(ctx, func(ctx context.Context) error {
		target, err := model.Query[models.User]().
			Where("id", "=", input.UserID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}

			return err
		}

		var employeeID *string
		var value any

		if trimmed := strings.TrimSpace(input.EmployeeID); trimmed != "" {
			if err := assertUserEmployee(ctx, trimmed, input.OrganizationID); err != nil {
				return err
			}

			if err := assertEmployeeUnlinked(ctx, trimmed, input.OrganizationID, target.ID); err != nil {
				return err
			}

			employeeID = &trimmed
			value = trimmed
		}

		updated, err := db.Table("User").
			Where("id", "=", target.ID).
			Update(ctx, db.Values{
				"employeeId": value,
				"updatedAt":  date.Now(ctx),
			})
		if err != nil {
			if db.IsUniqueViolation(err) {
				return ErrUserEmployeeLinked
			}

			return err
		}

		if updated != 1 {
			return ErrUserNotFound
		}

		previous := map[string]any{"employeeId": target.EmployeeID}

		target.EmployeeID = employeeID
		user = target

		return Record(ctx, input.Actor, AuditEntry{
			Action:        "UPDATE",
			EntityType:    "User",
			EntityID:      target.ID,
			PreviousValue: previous,
			NewValue:      map[string]any{"employeeId": employeeID},
		})
	})

	return user, err
}

// assertUserEmployee refuses an employee of another organization.
func assertUserEmployee(ctx context.Context, employeeID, organizationID string) error {
	if _, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserEmployeeNotFound
		}

		return err
	}

	return nil
}

// assertEmployeeUnlinked refuses an employee that another account already holds.
func assertEmployeeUnlinked(ctx context.Context, employeeID, organizationID, exceptUserID string) error {
	builder := model.Query[models.User]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID)

	if exceptUserID != "" {
		builder = builder.Where("id", "<>", exceptUserID)
	}

	if _, err := builder.First(ctx); err == nil {
		return ErrUserEmployeeLinked
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	return nil
}
