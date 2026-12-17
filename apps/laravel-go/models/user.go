package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

// User is a portal account. It maps the "User" table the legacy Prisma schema
// owns, so the columns keep their original names.
type User struct {
	model.Model

	ID                  string     `json:"id" db:"id"`
	OrganizationID      string     `json:"organization_id" db:"organizationId"`
	EmployeeID          *string    `json:"employee_id,omitempty" db:"employeeId"`
	Name                string     `json:"name" db:"name"`
	Email               string     `json:"email" db:"email"`
	PasswordHash        string     `json:"-" db:"passwordHash"`
	Role                Role       `json:"role" db:"role"`
	IsActive            bool       `json:"is_active" db:"isActive"`
	FailedLoginAttempts int        `json:"-" db:"failedLoginAttempts"`
	LockedUntil         *time.Time `json:"-" db:"lockedUntil"`
	MFASecret           *string    `json:"-" db:"mfaSecret"`
	MFAEnabled          bool       `json:"mfa_enabled" db:"mfaEnabled"`
	MFABackupCodes      []string   `json:"-" db:"mfaBackupCodes"`
	CreatedAt           time.Time  `json:"created_at" db:"createdAt"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the account belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns. Laravel names tables
// in snake case, so the model names the table the schema uses.
func (User) TableName() string {
	return "User"
}

// AuthIdentifier is the user's ID, which the session stores.
func (u User) AuthIdentifier() string {
	return u.ID
}

// AuthPassword is the user's stored password hash. The session signs it, so
// every other session stops working once the password changes.
func (u User) AuthPassword() string {
	return u.PasswordHash
}

// AuthRememberToken returns the remember token. The legacy schema has no
// remember token column, so "remember me" stays off.
func (u User) AuthRememberToken() string {
	return ""
}

// MailAddress is the address the framework sends mail to.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// CurrentUser returns the signed-in user, or nil for a guest.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
