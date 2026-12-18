package services_test

import (
	"testing"
	"time"

	"app/services"
)

// The codes were produced by the legacy portal's TOTP implementation, so the
// authenticator apps users already set up keep working.
func TestTOTPCodesMatchTheLegacyImplementation(t *testing.T) {
	secret := "JBSWY3DPEHPK3PXP"

	for counter, want := range map[int64]string{
		1:         "996554",
		2:         "602287",
		123456789: "010058",
	} {
		code, err := services.TOTPCode(secret, counter)
		if err != nil {
			t.Fatal(err)
		}

		if code != want {
			t.Fatalf("counter %d produced %s, want %s", counter, code, want)
		}
	}
}

func TestVerifyTOTPAcceptsOneStepOfDrift(t *testing.T) {
	secret := "JBSWY3DPEHPK3PXP"
	at := time.Unix(1_700_000_000, 0)

	code, err := services.TOTPCode(secret, at.Unix()/30)
	if err != nil {
		t.Fatal(err)
	}

	if !services.VerifyTOTP(secret, code, at) {
		t.Fatal("the current code did not verify")
	}

	previous, err := services.TOTPCode(secret, at.Unix()/30-1)
	if err != nil {
		t.Fatal(err)
	}

	if !services.VerifyTOTP(secret, previous, at) {
		t.Fatal("the previous code did not verify")
	}

	old, err := services.TOTPCode(secret, at.Unix()/30-5)
	if err != nil {
		t.Fatal(err)
	}

	if services.VerifyTOTP(secret, old, at) {
		t.Fatal("an old code verified")
	}
}

func TestVerifyTOTPRejectsMalformedCodes(t *testing.T) {
	secret := "JBSWY3DPEHPK3PXP"

	for _, code := range []string{"", "12345", "1234567", "abcdef", "99 999"} {
		if services.VerifyTOTP(secret, code, time.Now()) {
			t.Fatalf("the code %q verified", code)
		}
	}
}

func TestBackupCodesAreSingleUse(t *testing.T) {
	codes := services.GenerateBackupCodes(3)
	if len(codes) != 3 {
		t.Fatalf("generated %d codes, want 3", len(codes))
	}

	hashes := make([]string, 0, len(codes))
	for _, code := range codes {
		hashes = append(hashes, services.HashBackupCode(code))
	}

	remaining, ok := services.ConsumeBackupCode(hashes, codes[0])
	if !ok {
		t.Fatal("the backup code did not match")
	}

	if len(remaining) != len(hashes)-1 {
		t.Fatalf("%d codes remain, want %d", len(remaining), len(hashes)-1)
	}

	if _, ok := services.ConsumeBackupCode(remaining, codes[0]); ok {
		t.Fatal("the backup code verified twice")
	}

	if _, ok := services.ConsumeBackupCode(remaining, codes[1]); !ok {
		t.Fatal("the second backup code did not match")
	}
}
