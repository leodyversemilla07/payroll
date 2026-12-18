package services_test

import (
	"strings"
	"testing"

	"app/services"
)

// The vector was produced by the legacy portal's scrypt implementation, so the
// portal keeps accepting the passwords it stored.
func TestLegacyPasswordsVerify(t *testing.T) {
	hash := "scrypt$v=1$16384$8$1$4635f90a1d0e92886c2914e42c2fbc13$f9hu94WeEV86e9QU-acBcJMRLBACRflfdnrNjpz-jFOaJDjLq9fwVdU0gj7ZRjvBG5nD27YvIYtEFllBvUAQZg"

	if !services.VerifyLegacyPassword("correct horse battery staple", hash) {
		t.Fatal("the legacy hash did not verify")
	}

	if services.VerifyLegacyPassword("wrong password", hash) {
		t.Fatal("the legacy hash verified the wrong password")
	}
}

func TestLegacyPasswordsRejectMalformedHashes(t *testing.T) {
	for _, hash := range []string{
		"",
		"scrypt",
		"scrypt$v=1$16384$8$1$salt",
		"bcrypt$v=1$16384$8$1$4635f90a1d0e92886c2914e42c2fbc13$f9hu94WeEV86e9QU-acBcJMRLBACRflfdnrNjpz-jFOaJDjLq9fwVdU0gj7ZRjvBG5nD27YvIYtEFllBvUAQZg",
		"scrypt$v=2$16384$8$1$4635f90a1d0e92886c2914e42c2fbc13$f9hu94WeEV86e9QU-acBcJMRLBACRflfdnrNjpz-jFOaJDjLq9fwVdU0gj7ZRjvBG5nD27YvIYtEFllBvUAQZg",
		"scrypt$v=1$1024$8$1$4635f90a1d0e92886c2914e42c2fbc13$f9hu94WeEV86e9QU-acBcJMRLBACRflfdnrNjpz-jFOaJDjLq9fwVdU0gj7ZRjvBG5nD27YvIYtEFllBvUAQZg",
		"scrypt$v=1$16384$8$1$not-hex$f9hu94WeEV86e9QU-acBcJMRLBACRflfdnrNjpz-jFOaJDjLq9fwVdU0gj7ZRjvBG5nD27YvIYtEFllBvUAQZg",
	} {
		if services.VerifyLegacyPassword("correct horse battery staple", hash) {
			t.Fatalf("the malformed hash %q verified", hash)
		}
	}
}

func TestLegacyPasswordsRoundTrip(t *testing.T) {
	hash, err := services.HashLegacyPassword("a long enough password")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(hash, "scrypt$v=1$16384$8$1$") {
		t.Fatalf("the hash %q does not carry the legacy format", hash)
	}

	if !services.VerifyLegacyPassword("a long enough password", hash) {
		t.Fatal("the hash did not verify")
	}

	if services.VerifyLegacyPassword("another password", hash) {
		t.Fatal("the hash verified the wrong password")
	}
}
