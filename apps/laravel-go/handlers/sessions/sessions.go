package sessions

import (
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const (
	// maxFailedAttempts is the number of wrong passwords that lock an account.
	maxFailedAttempts = 5

	// lockDuration is how long a locked account stays locked.
	lockDuration = 15 * time.Minute

	// mfaTicketLifetime is how long a second-factor challenge stays valid.
	mfaTicketLifetime = 5 * time.Minute
)

// Login is the sign-in form.
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

// Rules are the form's validation rules.
func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Create shows the sign-in page.
func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

// Store signs the user in.
//
// The portal verifies the passwords the legacy stack wrote as well as the
// bcrypt hashes it writes itself, so accounts keep working while the
// migration runs. A successful sign-in with a legacy hash replaces it with a
// bcrypt hash.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + models.NormalizeEmail(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On(
				"email",
				"Too many login attempts. Please try again in :seconds seconds.",
			))
		}

		return web.Fail(err)
	}

	user, err := models.Users{}.FindForLogin(r.Context(), form.Email)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		// Verifying against a dummy hash keeps a missing account as costly
		// as a wrong password.
		services.VerifyPassword(r.Context(), form.Password, services.DummyPasswordHash())

		return failedLogin(r, key, limit)
	}

	now := date.Now(r.Context())
	locked := user.LockedUntil != nil && user.LockedUntil.After(now)
	matches := services.VerifyPassword(r.Context(), form.Password, user.PasswordHash)

	if locked || !matches {
		if !locked {
			if err := recordFailedAttempt(r, user); err != nil {
				return web.Fail(err)
			}
		}

		return failedLogin(r, key, limit)
	}

	if user.FailedLoginAttempts > 0 || user.LockedUntil != nil {
		if err := model.Update(r.Context(), user, db.Values{
			"failedLoginAttempts": 0,
			"lockedUntil":         nil,
			"updatedAt":           now,
		}); err != nil {
			return web.Fail(err)
		}
	}

	if services.NeedsRehash(r.Context(), user.PasswordHash) {
		hashed, err := services.HashPassword(r.Context(), form.Password)
		if err != nil {
			return web.Fail(err)
		}

		if err := model.Update(r.Context(), user, db.Values{
			"passwordHash": hashed,
			"updatedAt":    now,
		}); err != nil {
			return web.Fail(err)
		}

		user.PasswordHash = hashed
	}

	if user.MFAEnabled && user.MFASecret != nil {
		ticket, err := models.IssueMfaTicket(r.Context(), user.ID, mfaTicketLifetime)
		if err != nil {
			return web.Fail(err)
		}

		r.Session().Put(models.MfaTicketSessionKey, ticket)

		return web.RedirectRoute("mfa.challenge")
	}

	if err := auth.Login[models.User](r, user, false); err != nil {
		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// Destroy signs the user out.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

// failedLogin refuses the sign-in without saying which part was wrong.
func failedLogin(r *web.Request, key string, limit rate.Limit) *web.Response {
	if err := rate.Hit(r, key, limit); err != nil {
		return web.Fail(err)
	}

	return web.Fail(&web.InputError{Fields: validation.Errors{{
		Field:    "email",
		Messages: []string{"These credentials do not match our records."},
	}}})
}

// recordFailedAttempt counts a wrong password and locks the account once it
// reaches the limit.
func recordFailedAttempt(r *web.Request, user *models.User) error {
	now := date.Now(r.Context())
	attempts := user.FailedLoginAttempts + 1

	values := db.Values{
		"failedLoginAttempts": attempts,
		"updatedAt":           now,
	}
	if attempts >= maxFailedAttempts {
		values["failedLoginAttempts"] = 0
		values["lockedUntil"] = now.Add(lockDuration)
	}

	return model.Update(r.Context(), user, values)
}
