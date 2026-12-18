package models

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Users loads and updates portal accounts. It replaces the framework's
// model-backed provider so a deactivated account can neither sign in nor keep
// the session it already has.
type Users struct{}

// Find returns the active user with the given ID, or nil when no active
// account matches. The session calls it on every request, so omitting a user
// signs them out.
func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().
		Where("id", "=", id).
		Where("isActive", "=", true).
		First(ctx)

	return auth.Found(&user, err)
}

// FindForLogin returns the active user with the given email address, or nil
// when no active account matches.
func (Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	user, err := model.Query[User]().
		Where("email", "=", NormalizeEmail(login)).
		Where("isActive", "=", true).
		First(ctx)

	return auth.Found(&user, err)
}

// FindByEmail returns the user with the given email address, or nil when no
// account matches. A deactivated account is returned here on purpose: the
// password of a dismissed employee can still be reset by an administrator,
// and the reset never opens a session, because Find only returns an active
// account.
func (Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().
		Where("email", "=", NormalizeEmail(email)).
		First(ctx)

	return auth.Found(&user, err)
}

// UpdatePassword stores the bcrypt hash of the user's new password.
func (Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	return model.Update(ctx, user, db.Values{
		"passwordHash": hash,
		"updatedAt":    date.Now(ctx),
	})
}

// UpdateRememberToken does nothing: the legacy schema has no remember token
// column, so the portal never issues a remember cookie.
func (Users) UpdateRememberToken(_ context.Context, _ *User, _ string) error {
	return nil
}

// NormalizeEmail returns the address as the portal stores it.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
