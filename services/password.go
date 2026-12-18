package services

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"

	"go.laravel.com/hash"
	"golang.org/x/crypto/scrypt"
)

const (
	// legacyScryptPrefix marks the scrypt hashes the legacy portal wrote.
	legacyScryptPrefix = "scrypt$"

	legacyScryptCost            = 16384
	legacyScryptBlockSize       = 8
	legacyScryptParallelization = 1
	legacyScryptKeyLength       = 64
)

// legacyDummyHash is a well-formed scrypt hash of a random password.
// Verifying against it keeps the time a failed sign-in takes the same whether
// or not the account exists.
const legacyDummyHash = "scrypt$v=1$16384$8$1$00000000000000000000000000000000$p5vid_QWQzFkNgNog0jke_hs45AKY7i8GoN8CQ8ltVXNo5oQbwobh2bKdnj9qMNhXCPDs7DGtx4ktWKMuPmaBw"

// HashPassword hashes a password with the framework's bcrypt hasher.
func HashPassword(ctx context.Context, password string) (string, error) {
	return hash.Make(ctx, password)
}

// VerifyPassword reports whether the password matches the stored hash. It
// accepts the bcrypt hashes the framework writes and the scrypt hashes the
// legacy portal wrote, so accounts keep working while the migration runs.
func VerifyPassword(ctx context.Context, password, encoded string) bool {
	if strings.HasPrefix(encoded, legacyScryptPrefix) {
		return VerifyLegacyPassword(password, encoded)
	}

	return hash.From(ctx).CheckLogin(password, encoded)
}

// VerifyLegacyPassword reports whether the password matches a scrypt hash the
// legacy portal wrote.
func VerifyLegacyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 7 {
		return false
	}

	if parts[0] != "scrypt" || parts[1] != "v=1" {
		return false
	}

	cost, err := strconv.Atoi(parts[2])
	if err != nil {
		return false
	}

	blockSize, err := strconv.Atoi(parts[3])
	if err != nil {
		return false
	}

	parallelization, err := strconv.Atoi(parts[4])
	if err != nil {
		return false
	}

	if cost != legacyScryptCost || blockSize != legacyScryptBlockSize || parallelization != legacyScryptParallelization {
		return false
	}

	salt, err := hex.DecodeString(parts[5])
	if err != nil || len(salt) != 16 {
		return false
	}

	expected, err := base64.RawURLEncoding.DecodeString(parts[6])
	if err != nil || len(expected) != legacyScryptKeyLength {
		return false
	}

	// The legacy implementation passes the salt as its hexadecimal text, not
	// as the bytes it encodes.
	actual, err := scrypt.Key([]byte(password), []byte(parts[5]), cost, blockSize, parallelization, legacyScryptKeyLength)
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// HashLegacyPassword hashes a password the way the legacy portal did, with
// scrypt. The portal verifies these hashes while accounts move to bcrypt.
func HashLegacyPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// The legacy implementation passes the salt as its hexadecimal text, not
	// as the bytes it encodes, so the portal keeps using the same salt.
	text := hex.EncodeToString(salt)

	key, err := scrypt.Key([]byte(password), []byte(text), legacyScryptCost, legacyScryptBlockSize, legacyScryptParallelization, legacyScryptKeyLength)
	if err != nil {
		return "", err
	}

	return strings.Join([]string{
		"scrypt",
		"v=1",
		strconv.Itoa(legacyScryptCost),
		strconv.Itoa(legacyScryptBlockSize),
		strconv.Itoa(legacyScryptParallelization),
		text,
		base64.RawURLEncoding.EncodeToString(key),
	}, "$"), nil
}

// NeedsRehash reports whether the stored hash should be replaced with a fresh
// bcrypt hash. Legacy scrypt hashes always need one.
func NeedsRehash(ctx context.Context, encoded string) bool {
	if strings.HasPrefix(encoded, legacyScryptPrefix) {
		return true
	}

	return hash.From(ctx).NeedsRehash(encoded)
}

// DummyPasswordHash is the hash a sign-in attempt verifies against when no
// account matches, so a missing account costs the same as a wrong password.
func DummyPasswordHash() string {
	return legacyDummyHash
}
