package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanResetTheirPasswordFromEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	token := strings.TrimPrefix(link.Path, "/reset-password/")
	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword")
	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-secure-password"},
		"password_confirmation": {"new-secure-password"},
	}).AssertRedirect("/login")

	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetLinkExpired")
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertInvalid("email").AssertGuest()
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"new-secure-password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestExpiredPasswordResetLinksAreRejected(t *testing.T) {
	client := tests.New(t)

	client.Get("/reset-password/invalid-token?email=missing@example.com").
		AssertOK().
		AssertInertia("Auth/ResetLinkExpired")
}
