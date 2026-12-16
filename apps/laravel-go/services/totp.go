package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	// base32Alphabet is the RFC 4648 alphabet authenticator apps expect.
	base32Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"

	// totpPeriod is the length of a TOTP time step, in seconds.
	totpPeriod = 30

	// totpDigits is the length of a TOTP code.
	totpDigits = 6

	// totpWindow is the number of time steps of drift allowed on either side.
	totpWindow = 1
)

// GenerateTOTPSecret returns a new 20-byte secret, base32 encoded.
func GenerateTOTPSecret() (string, error) {
	buffer := make([]byte, 20)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buffer), nil
}

// TOTPCode returns the code the secret generates for the given counter.
func TOTPCode(secret string, counter int64) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", err
	}

	var message [8]byte
	binary.BigEndian.PutUint64(message[:], uint64(counter))

	mac := hmac.New(sha1.New, key)
	mac.Write(message[:])
	digest := mac.Sum(nil)

	offset := digest[len(digest)-1] & 0x0f
	value := (uint32(digest[offset]&0x7f) << 24) |
		(uint32(digest[offset+1]) << 16) |
		(uint32(digest[offset+2]) << 8) |
		uint32(digest[offset+3])

	return fmt.Sprintf("%0*d", totpDigits, value%1000000), nil
}

// VerifyTOTP reports whether the code is the one the secret generates at the
// given time, allowing one time step of drift on either side.
func VerifyTOTP(secret, code string, now time.Time) bool {
	normalized := strings.ReplaceAll(code, " ", "")
	if len(normalized) != totpDigits || !isDigits(normalized) {
		return false
	}

	counter := now.Unix() / totpPeriod
	for offset := -totpWindow; offset <= totpWindow; offset++ {
		candidate, err := TOTPCode(secret, counter+int64(offset))
		if err != nil {
			return false
		}

		if hmac.Equal([]byte(candidate), []byte(normalized)) {
			return true
		}
	}

	return false
}

// HashBackupCode returns the hash a backup code is stored as.
func HashBackupCode(code string) string {
	normalized := strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(code))
	sum := sha256.Sum256([]byte(normalized))

	return hex.EncodeToString(sum[:])
}

// ConsumeBackupCode returns the hashes that remain when the code matches one
// of them. The matched code is single use, so it leaves the list.
func ConsumeBackupCode(hashes []string, code string) ([]string, bool) {
	input := HashBackupCode(code)

	for i, hash := range hashes {
		if hash != input {
			continue
		}

		remaining := make([]string, 0, len(hashes)-1)
		remaining = append(remaining, hashes[:i]...)
		remaining = append(remaining, hashes[i+1:]...)

		return remaining, true
	}

	return hashes, false
}

// GenerateBackupCodes returns count human-friendly backup codes.
func GenerateBackupCodes(count int) []string {
	codes := make([]string, 0, count)
	for i := 0; i < count; i++ {
		buffer := make([]byte, 4)
		if _, err := rand.Read(buffer); err != nil {
			continue
		}

		raw := strings.ToUpper(hex.EncodeToString(buffer))
		codes = append(codes, raw[:4]+"-"+raw[4:])
	}

	return codes
}

// OTPAuthURI returns the otpauth:// URI an authenticator app scans.
func OTPAuthURI(account, secret, issuer string) string {
	return fmt.Sprintf(
		"otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=%d&period=%d",
		url.PathEscape(issuer),
		url.PathEscape(account),
		secret,
		url.PathEscape(issuer),
		totpDigits,
		totpPeriod,
	)
}

func isDigits(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}
