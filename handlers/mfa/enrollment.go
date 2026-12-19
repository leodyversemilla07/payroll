package mfa

import (
	"encoding/base64"
	"net/http"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
	"go.laravel.com/config"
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

// backupCodeCount is the number of backup codes an account holds.
const backupCodeCount = 10

// ConfirmInput is the code the user types to confirm the MFA setup.
type ConfirmInput struct {
	Code string `json:"code"`
}

// Rules validates the confirmation code.
func (c ConfirmInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.Code, rule.Required, rule.Min(1), rule.Max(32)),
	)
}

// PasswordInput is the password of the account, which a sensitive change of
// the second factor requires.
type PasswordInput struct {
	Password string `json:"password"`
}

// Rules validates the password.
func (p PasswordInput) Rules() validation.Rules {
	return validation.For(&p,
		rule.Field(&p.Password, rule.Required, rule.Min(1), rule.Max(1024)),
	)
}

// DisableInput is the password and the code that turn MFA off.
type DisableInput struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

// Rules validates the password and the code.
func (d DisableInput) Rules() validation.Rules {
	return validation.For(&d,
		rule.Field(&d.Password, rule.Required, rule.Min(1), rule.Max(1024)),
		rule.Field(&d.Code, rule.Required, rule.Min(1), rule.Max(32)),
	)
}

// Security renders the account's security page.
//
// The page is the account holder's own: it shows whether the second factor is
// on, and while a setup waits for its first code it shows the secret and its
// QR again, so the page can be reloaded without losing the setup.
func Security(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	state := map[string]any{
		"enabled": user.MFAEnabled,
	}

	if !user.MFAEnabled && user.MFASecret != nil && *user.MFASecret != "" {
		uri := services.OTPAuthURI(user.Email, *user.MFASecret, config.From(r).App.Name)

		qr, err := qrDataURL(uri)
		if err != nil {
			return web.Fail(err)
		}

		state["setup_pending"] = true
		state["secret"] = *user.MFASecret
		state["qr"] = qr
	}

	return inertia.Render("Security", inertia.Props{
		"mfa": state,
	})
}

// Setup starts the MFA setup. It generates a secret and stores it on the
// account; the security page shows its QR until a code confirms it. Starting
// the setup never turns the second factor on.
func Setup(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.MFAEnabled {
		return web.RedirectRoute("security")
	}

	secret, err := services.GenerateTOTPSecret()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r.Context(), user, db.Values{
		"mfaSecret": secret,
		"updatedAt": date.Now(r.Context()),
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("security")
}

// Confirm verifies the first code and turns the second factor on. The backup
// codes are shown once and stored only as hashes.
func Confirm(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.MFAEnabled {
		return web.RedirectRoute("security")
	}

	if user.MFASecret == nil || *user.MFASecret == "" {
		return flashError(r, "The multi-factor setup has not been started.")
	}

	var input ConfirmInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	code := strings.TrimSpace(input.Code)

	if !services.VerifyTOTP(*user.MFASecret, code, date.Now(r.Context())) {
		return web.Fail(invalidCode())
	}

	codes := services.GenerateBackupCodes(backupCodeCount)
	hashed := make([]string, 0, len(codes))

	for _, backup := range codes {
		hashed = append(hashed, services.HashBackupCode(backup))
	}

	if err := model.Update(r.Context(), user, db.Values{
		"mfaEnabled":     true,
		"mfaBackupCodes": hashed,
		"updatedAt":      date.Now(r.Context()),
	}); err != nil {
		return web.Fail(err)
	}

	if err := services.Record(r.Context(), services.Actor(user, r), services.AuditEntry{
		Action:     "UPDATE",
		EntityType: "User",
		EntityID:   user.ID,
		NewValue:   map[string]any{"mfaEnabled": true},
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "backupCodes", codes)

	return web.RedirectRoute("security")
}

// RegenerateBackupCodes replaces the backup codes of the account. It requires
// the password, so a stolen session alone cannot lock the account holder out
// of the old codes.
func RegenerateBackupCodes(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if !mfaReady(user) {
		return flashError(r, "The multi-factor authentication is not enabled for this account.")
	}

	var input PasswordInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	if !services.VerifyPassword(r.Context(), input.Password, user.PasswordHash) {
		return web.Fail(invalidPassword())
	}

	codes := services.GenerateBackupCodes(backupCodeCount)
	hashed := make([]string, 0, len(codes))

	for _, backup := range codes {
		hashed = append(hashed, services.HashBackupCode(backup))
	}

	if err := model.Update(r.Context(), user, db.Values{
		"mfaBackupCodes": hashed,
		"updatedAt":      date.Now(r.Context()),
	}); err != nil {
		return web.Fail(err)
	}

	if err := services.Record(r.Context(), services.Actor(user, r), services.AuditEntry{
		Action:     "UPDATE",
		EntityType: "User",
		EntityID:   user.ID,
		NewValue:   map[string]any{"mfaBackupCodesRegenerated": true},
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "backupCodes", codes)

	return web.RedirectRoute("security")
}

// Disable turns the second factor off. It requires the password and a valid
// code, so a stolen session alone cannot remove the second factor.
func Disable(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if !mfaReady(user) {
		return flashError(r, "The multi-factor authentication is not enabled for this account.")
	}

	var input DisableInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	if !services.VerifyPassword(r.Context(), input.Password, user.PasswordHash) {
		return web.Fail(invalidPassword())
	}

	code := strings.TrimSpace(input.Code)

	valid := services.VerifyTOTP(*user.MFASecret, code, date.Now(r.Context()))

	if !valid {
		if _, ok := services.ConsumeBackupCode(user.MFABackupCodes, code); ok {
			valid = true
		}
	}

	if !valid {
		return web.Fail(invalidCode())
	}

	// The secret ends at NULL. The row is written directly, because the model
	// holds a secret and the column must be cleared, not merely changed.
	updated, err := db.Table("User").
		Where("id", "=", user.ID).
		Update(r.Context(), db.Values{
			"mfaEnabled":     false,
			"mfaSecret":      nil,
			"mfaBackupCodes": []string{},
			"updatedAt":      date.Now(r.Context()),
		})
	if err != nil {
		return web.Fail(err)
	}

	if updated != 1 {
		return web.Fail(web.Errorf(http.StatusConflict, "The account changed; reload the page and try again."))
	}

	if err := services.Record(r.Context(), services.Actor(user, r), services.AuditEntry{
		Action:     "UPDATE",
		EntityType: "User",
		EntityID:   user.ID,
		NewValue:   map[string]any{"mfaEnabled": false},
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The multi-factor authentication is turned off.",
	})

	return web.RedirectRoute("security")
}

// mfaReady reports whether the account has the second factor on.
func mfaReady(user *models.User) bool {
	return user.MFAEnabled && user.MFASecret != nil && *user.MFASecret != ""
}

// flashError sends an error toast back to the security page.
func flashError(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "toast", map[string]string{
		"type":    "error",
		"message": message,
	})

	return web.RedirectRoute("security")
}

// invalidCode is the error of a code that the secret does not generate.
func invalidCode() *web.InputError {
	return &web.InputError{Fields: validation.Errors{{
		Field:    "code",
		Messages: []string{"That code is not valid."},
	}}}
}

// invalidPassword is the error of a password that does not match the account.
func invalidPassword() *web.InputError {
	return &web.InputError{Fields: validation.Errors{{
		Field:    "password",
		Messages: []string{"That password is not correct."},
	}}}
}

// qrDataURL renders the otpauth URI as a PNG data URL the page shows as a QR.
func qrDataURL(uri string) (string, error) {
	png, err := qrcode.Encode(uri, qrcode.Medium, 240)
	if err != nil {
		return "", err
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), nil
}
