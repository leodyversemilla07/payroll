package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestUsersWithMfaAreAskedForTheirSecondFactor(t *testing.T) {
	client := tests.New(t)
	secret := "JBSWY3DPEHPK3PXP"
	user := client.Create(factories.User.State(factories.WithMFA(secret, nil)))

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/mfa/challenge").AssertGuest()

	client.Get("/mfa/challenge").AssertOK().AssertInertia("Auth/MfaChallenge")

	code, err := services.TOTPCode(secret, client.Now().Unix()/30)
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/mfa/verify", url.Values{"code": {code}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestBackupCodesSignUsersInOnce(t *testing.T) {
	client := tests.New(t)
	secret := "JBSWY3DPEHPK3PXP"
	backupCode := "ABCD-1234"
	user := client.Create(factories.User.State(factories.WithMFA(secret, []string{
		services.HashBackupCode(backupCode),
	})))

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/mfa/challenge")

	client.Post("/mfa/verify", url.Values{"code": {backupCode}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	fresh, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(fresh.MFABackupCodes) != 0 {
		t.Fatalf("%d backup codes remain, want 0", len(fresh.MFABackupCodes))
	}
}

func TestAWrongSecondFactorEndsTheSignIn(t *testing.T) {
	client := tests.New(t)
	secret := "JBSWY3DPEHPK3PXP"
	user := client.Create(factories.User.State(factories.WithMFA(secret, nil)))

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/mfa/challenge")

	client.Post("/mfa/verify", url.Values{"code": {"000000"}}).
		AssertInvalid("code").
		AssertGuest()
}

func TestGuestsCannotOpenTheSecondFactorChallenge(t *testing.T) {
	client := tests.New(t)

	client.Get("/mfa/challenge").AssertRedirect("/login")
}
