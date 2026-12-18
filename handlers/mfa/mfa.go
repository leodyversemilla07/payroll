package mfa

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Verification is the second-factor form.
type Verification struct {
	Code string `json:"code"`
}

// Rules are the form's validation rules.
func (f *Verification) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(32)),
	)
}

// Show asks for the authenticator or backup code.
func Show(r *web.Request) *web.Response {
	if _, ok := r.Session().Value[string](models.MfaTicketSessionKey); !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/MfaChallenge")
}

// Verify checks the second factor and signs the user in.
//
// The ticket is spent as it is read, so a wrong code ends the sign-in and
// the user starts over, and a ticket never works twice.
func Verify(r *web.Request) *web.Response {
	form, err := r.Validate[Verification]()
	if err != nil {
		return web.Fail(err)
	}

	token, ok := r.Session().Value[string](models.MfaTicketSessionKey)
	if !ok {
		return web.RedirectRoute("login")
	}

	user, err := models.RedeemMfaTicket(r.Context(), token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		r.Session().Forget(models.MfaTicketSessionKey)

		inertia.Flash(r, "toast", map[string]string{
			"type":    "error",
			"message": "That verification session expired. Please sign in again.",
		})

		return web.RedirectRoute("login")
	}

	code := strings.TrimSpace(form.Code)
	valid := false

	if user.MFASecret != nil && services.VerifyTOTP(*user.MFASecret, code, date.Now(r.Context())) {
		valid = true
	} else if remaining, ok := services.ConsumeBackupCode(user.MFABackupCodes, code); ok {
		if err := model.Update(r.Context(), user, db.Values{
			"mfaBackupCodes": remaining,
			"updatedAt":      date.Now(r.Context()),
		}); err != nil {
			return web.Fail(err)
		}

		valid = true
	}

	if !valid {
		return web.Fail(&web.InputError{Fields: validation.Errors{{
			Field:    "code",
			Messages: []string{"That code is not valid."},
		}}})
	}

	r.Session().Forget(models.MfaTicketSessionKey)

	if err := auth.Login[models.User](r, user, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
