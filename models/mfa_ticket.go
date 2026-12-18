package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// MfaTicketSessionKey is the session key that holds the pending second-factor
// ticket of a sign-in that has not finished yet.
const MfaTicketSessionKey = "mfa_ticket"

// MfaTicket is the short-lived ticket that carries a sign-in between the
// password check and the second factor. It maps the "MfaTicket" table the
// legacy Prisma schema owns.
type MfaTicket struct {
	model.Model

	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"userId"`
	TokenHash string    `json:"-" db:"tokenHash"`
	ExpiresAt time.Time `json:"expires_at" db:"expiresAt"`
	CreatedAt time.Time `json:"created_at" db:"createdAt"`
}

// TableName is the table the legacy Prisma schema owns.
func (MfaTicket) TableName() string {
	return "MfaTicket"
}

// IssueMfaTicket stores a ticket for the user and returns its secret token.
// Only the hash of the token is stored, so a leaked database row cannot be
// replayed against the portal.
func IssueMfaTicket(ctx context.Context, userID string, ttl time.Duration) (string, error) {
	token, err := RandomToken()
	if err != nil {
		return "", err
	}

	now := date.Now(ctx)
	ticket := MfaTicket{
		ID:        uuid.NewString(),
		UserID:    userID,
		TokenHash: HashToken(token),
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}
	if err := model.Create(ctx, &ticket); err != nil {
		return "", err
	}

	return token, nil
}

// RedeemMfaTicket consumes the ticket the token names and returns its user.
// The ticket is deleted as it is read, so it works only once. It returns nil
// when the ticket is unknown, expired, or its user is no longer active.
func RedeemMfaTicket(ctx context.Context, token string) (*User, error) {
	hash := HashToken(token)

	ticket, err := model.Query[MfaTicket]().Where("tokenHash", "=", hash).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if _, err := model.Query[MfaTicket]().Where("tokenHash", "=", hash).Delete(ctx); err != nil {
		return nil, err
	}

	if !ticket.ExpiresAt.After(date.Now(ctx)) {
		return nil, nil
	}

	user, err := model.Query[User]().
		Where("id", "=", ticket.UserID).
		Where("isActive", "=", true).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// HashToken returns the hash a token is stored as.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// RandomToken returns a URL-safe secret of 32 random bytes.
func RandomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}
