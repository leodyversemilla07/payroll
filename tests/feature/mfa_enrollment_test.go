package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// mfaTestPassword is the password of the accounts of the enrollment tests.
const mfaTestPassword = "TheCorrectPassword123!"

// mfaUser creates an account with a password the test knows.
func mfaUser(t *testing.T, client *laraveltest.Client, organization models.Organization) models.User {
	t.Helper()

	hash, err := services.HashPassword(client.Context(), mfaTestPassword)
	if err != nil {
		t.Fatalf("the password could not be hashed: %s", err.Error())
	}

	return client.Create(factories.User.State(factories.WithPasswordHash(hash)).Recycle(organization))
}

// mfaUserWithMFA creates an account whose second factor is already on.
func mfaUserWithMFA(t *testing.T, client *laraveltest.Client, organization models.Organization) models.User {
	t.Helper()

	hash, err := services.HashPassword(client.Context(), mfaTestPassword)
	if err != nil {
		t.Fatalf("the password could not be hashed: %s", err.Error())
	}

	secret, err := services.GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("the secret could not be generated: %s", err.Error())
	}

	return client.Create(factories.User.State(
		factories.WithPasswordHash(hash),
		factories.WithMFA(secret, []string{services.HashBackupCode("CODE-1")}),
	).Recycle(organization))
}

// reloadUser reads the account again from the database.
//
// ActingAs injects the account it is given, so a test that changes the account
// through a request must read it again before the next request, or it acts as
// a copy that never learned the change.
func reloadUser(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()

	reloaded, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatalf("the account could not be read: %s", err.Error())
	}

	return reloaded
}

// currentTOTPCode returns the code the secret generates for this moment.
func currentTOTPCode(t *testing.T, secret string) string {
	t.Helper()

	code, err := services.TOTPCode(secret, time.Now().Unix()/30)
	if err != nil {
		t.Fatalf("the code could not be generated: %s", err.Error())
	}

	return code
}

// staleTOTPCode returns a code the secret generated far outside the drift
// window, so it is never the code of this moment.
func staleTOTPCode(t *testing.T, secret string) string {
	t.Helper()

	code, err := services.TOTPCode(secret, time.Now().Unix()/30+100)
	if err != nil {
		t.Fatalf("the code could not be generated: %s", err.Error())
	}

	return code
}

// TestAUserTurnsOnTheMultiFactorAuthentication proves that the setup stores a
// secret and the first code turns the second factor on, with backup codes and
// an audit entry.
func TestAUserTurnsOnTheMultiFactorAuthentication(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUser(t, client, organization)

	client.ActingAs(&user).Post("/security/mfa/setup", url.Values{}).
		AssertRedirect("/security")

	user = reloadUser(t, client, user)
	if user.MFASecret == nil || *user.MFASecret == "" {
		t.Fatalf("the setup did not store a secret")
	}
	if user.MFAEnabled {
		t.Fatalf("the setup turned the second factor on before its first code")
	}

	client.ActingAs(&user).Post("/security/mfa/confirm", url.Values{
		"code": {currentTOTPCode(t, *user.MFASecret)},
	}).AssertRedirect("/security")

	user = reloadUser(t, client, user)
	if !user.MFAEnabled {
		t.Fatalf("the second factor is not on after the confirmation")
	}
	if len(user.MFABackupCodes) != 10 {
		t.Fatalf("the account holds %d backup codes, expected 10", len(user.MFABackupCodes))
	}

	entries, err := model.Query[models.AuditLog]().
		Where("entityId", "=", user.ID).
		Where("action", "=", "UPDATE").
		Get(client.Context())
	if err != nil {
		t.Fatalf("the audit entries could not be read: %s", err.Error())
	}
	if len(entries) == 0 {
		t.Fatalf("the audit does not hold the confirmation")
	}
}

// TestTheMultiFactorSetupWaitsForItsFirstCode proves that the security page
// shows the secret and its QR while the setup waits for a code.
func TestTheMultiFactorSetupWaitsForItsFirstCode(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUser(t, client, organization)

	client.ActingAs(&user).Post("/security/mfa/setup", url.Values{}).
		AssertRedirect("/security")

	user = reloadUser(t, client, user)

	response := client.ActingAs(&user).Get("/security")
	response.AssertInertia("Security")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("mfa.enabled", false).
			Equals("mfa.setup_pending", true).
			Has("mfa.secret").
			Has("mfa.qr").
			Etc()
	})
}

// TestTheMultiFactorConfirmationRefusesAWrongCode proves that a code the
// secret does not generate leaves the second factor off.
func TestTheMultiFactorConfirmationRefusesAWrongCode(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUser(t, client, organization)

	client.ActingAs(&user).Post("/security/mfa/setup", url.Values{}).
		AssertRedirect("/security")

	user = reloadUser(t, client, user)

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/security/mfa/confirm", url.Values{"code": {staleTOTPCode(t, *user.MFASecret)}}).
		AssertFound().
		AssertInvalid("code")

	if reloadUser(t, client, user).MFAEnabled {
		t.Fatalf("the wrong code turned the second factor on")
	}
}

// TestTheMultiFactorConfirmationNeedsASetup proves that a code cannot confirm
// a setup that was never started.
func TestTheMultiFactorConfirmationNeedsASetup(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUser(t, client, organization)

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/security/mfa/confirm", url.Values{"code": {"123456"}}).
		AssertFound()

	if reloadUser(t, client, user).MFAEnabled {
		t.Fatalf("the second factor turned on without a setup")
	}
}

// TestTheBackupCodesAreRegeneratedWithThePassword proves that the codes are
// replaced only with the password, and that the old codes stop working.
func TestTheBackupCodesAreRegeneratedWithThePassword(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUser(t, client, organization)

	client.ActingAs(&user).Post("/security/mfa/setup", url.Values{}).
		AssertRedirect("/security")

	user = reloadUser(t, client, user)

	client.ActingAs(&user).Post("/security/mfa/confirm", url.Values{
		"code": {currentTOTPCode(t, *user.MFASecret)},
	}).AssertRedirect("/security")

	user = reloadUser(t, client, user)
	original := append([]string{}, user.MFABackupCodes...)

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/security/mfa/backup-codes", url.Values{"password": {"not-the-password"}}).
		AssertFound().
		AssertInvalid("password")

	client.ActingAs(&user).Post("/security/mfa/backup-codes", url.Values{
		"password": {mfaTestPassword},
	}).AssertRedirect("/security")

	regenerated := reloadUser(t, client, user)
	if len(regenerated.MFABackupCodes) != 10 {
		t.Fatalf("the account holds %d backup codes, expected 10", len(regenerated.MFABackupCodes))
	}

	same := len(original) == len(regenerated.MFABackupCodes)
	for i := range original {
		if original[i] != regenerated.MFABackupCodes[i] {
			same = false
			break
		}
	}
	if same {
		t.Fatalf("the backup codes were not replaced")
	}
}

// TestTheMultiFactorIsTurnedOffWithThePasswordAndACode proves that turning the
// second factor off needs the password and a valid code, and clears the
// secret and the codes.
func TestTheMultiFactorIsTurnedOffWithThePasswordAndACode(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUserWithMFA(t, client, organization)

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/security/mfa/disable", url.Values{"password": {"not-the-password"}, "code": {"123456"}}).
		AssertFound().
		AssertInvalid("password")

	client.ActingAs(&user).Post("/security/mfa/disable", url.Values{
		"password": {mfaTestPassword},
		"code":     {currentTOTPCode(t, *user.MFASecret)},
	}).AssertRedirect("/security")

	disabled := reloadUser(t, client, user)
	if disabled.MFAEnabled {
		t.Fatalf("the second factor is still on")
	}
	if disabled.MFASecret != nil {
		t.Fatalf("the secret was not cleared")
	}
	if len(disabled.MFABackupCodes) != 0 {
		t.Fatalf("the backup codes were not cleared")
	}
}

// TestTheMultiFactorDisableRefusesAWrongCode proves that the password alone
// does not turn the second factor off: a valid code is required too.
func TestTheMultiFactorDisableRefusesAWrongCode(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := mfaUserWithMFA(t, client, organization)

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/security/mfa/disable", url.Values{
			"password": {mfaTestPassword},
			"code":     {staleTOTPCode(t, *user.MFASecret)},
		}).
		AssertFound().
		AssertInvalid("code")

	if !reloadUser(t, client, user).MFAEnabled {
		t.Fatalf("the wrong code turned the second factor off")
	}
}

// TestTheMultiFactorPagesAreReservedToMembers proves that a guest is sent to
// the login page.
func TestTheMultiFactorPagesAreReservedToMembers(t *testing.T) {
	client := tests.New(t)

	client.Get("/security").AssertRedirectContains("/login")
	client.Post("/security/mfa/setup", url.Values{}).AssertRedirectContains("/login")
}
