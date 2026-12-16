package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGuestsCanViewTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestInvalidCredentialsAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"incorrect-password"},
	}).AssertInvalid("email").AssertGuest()
}

func TestUsersWithLegacyPasswordsCanLogIn(t *testing.T) {
	client := tests.New(t)

	hash, err := services.HashLegacyPassword("legacy-password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.WithPasswordHash(hash)))

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"legacy-password"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	// The legacy hash is replaced with a bcrypt hash the first time the
	// account signs in successfully.
	fresh, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if fresh.PasswordHash == hash {
		t.Fatal("the legacy hash was kept")
	}

	if !services.VerifyPassword(client.Context(), "legacy-password", fresh.PasswordHash) {
		t.Fatal("the new hash does not verify")
	}
}

func TestInactiveUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactive))

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertInvalid("email").AssertGuest()
}

func TestLockedUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Locked(time.Now().Add(15 * time.Minute))))

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertInvalid("email").AssertGuest()
}

func TestWrongPasswordsLockTheAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for attempt := 1; attempt <= 4; attempt++ {
		client.Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"incorrect-password"},
		}).AssertInvalid("email").AssertGuest()
	}

	fresh, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if fresh.FailedLoginAttempts != 4 {
		t.Fatalf("%d failed attempts were recorded, want 4", fresh.FailedLoginAttempts)
	}

	if fresh.LockedUntil != nil {
		t.Fatal("the account was locked before the limit")
	}

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"incorrect-password"},
	}).AssertInvalid("email").AssertGuest()

	fresh, err = model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if fresh.LockedUntil == nil {
		t.Fatal("the account was not locked after the limit")
	}

	// The right password no longer opens the account while it is locked.
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertInvalid("email").AssertGuest()
}

func TestASuccessfulSignInClearsTheFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"incorrect-password"},
	}).AssertInvalid("email")

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	fresh, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if fresh.FailedLoginAttempts != 0 {
		t.Fatalf("%d failed attempts remain, want 0", fresh.FailedLoginAttempts)
	}
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()
}
