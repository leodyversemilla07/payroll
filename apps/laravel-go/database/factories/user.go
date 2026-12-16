package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// User creates a portal account in its own organization.
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		ID:             fake.UUID(),
		Name:           fake.Name(),
		Email:          fake.Unique().Email(),
		PasswordHash:   fake.Password(),
		Role:           models.RoleEmployee,
		IsActive:       true,
		MFABackupCodes: []string{},
		CreatedAt:      fake.Now(),
		UpdatedAt:      fake.Now(),
	}
}).For("organization", Organization)

// SuperAdmin makes the user a super administrator.
func SuperAdmin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleSuperAdmin
}

// HRAdmin makes the user an HR administrator.
func HRAdmin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleHRAdmin
}

// PayrollSpecialist makes the user a payroll specialist.
func PayrollSpecialist(_ *factory.Faker, user *models.User) {
	user.Role = models.RolePayrollSpecialist
}

// DepartmentManager makes the user a department manager.
func DepartmentManager(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleDepartmentManager
}

// Inactive deactivates the user, so the portal refuses the account.
func Inactive(_ *factory.Faker, user *models.User) {
	user.IsActive = false
}

// Locked locks the user out until the given time.
func Locked(until time.Time) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.LockedUntil = &until
	}
}

// WithPasswordHash stores the given hash as the user's password.
func WithPasswordHash(hash string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.PasswordHash = hash
	}
}

// WithMFA turns on the second factor of the user, with the given secret and
// hashed backup codes.
func WithMFA(secret string, backupCodes []string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.MFAEnabled = true
		user.MFASecret = &secret
		user.MFABackupCodes = backupCodes
	}
}
