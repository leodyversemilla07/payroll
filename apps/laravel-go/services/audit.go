package services

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// redacted replaces the value of a sensitive field in an audit entry.
const redacted = "[REDACTED]"

// The fields an audit entry never holds in the clear: the passwords, the
// secrets, the bank details, and the government numbers of an employee.
var sensitiveKey = regexp.MustCompile(`(?:password|secret|backupcode|bankaccount|bankname|tin|sssno|philhealthno|pagibigno|residentialaddress|contactnumber|dateofbirth)`)

// AuditActor is the user an audit entry belongs to.
type AuditActor struct {
	// UserID is the user who took the action.
	UserID string

	// OrganizationID is the organization the user belongs to.
	OrganizationID string

	// Email is the address of the user.
	Email string

	// IPAddress is the address of the browser that took the action.
	IPAddress string

	// UserAgent is the browser that took the action.
	UserAgent string
}

// Actor reads the actor of an action from the signed-in user and the request
// that carried it.
func Actor(user *models.User, r *web.Request) AuditActor {
	actor := AuditActor{
		UserID:         user.ID,
		OrganizationID: user.OrganizationID,
		Email:          user.Email,
	}

	if r == nil {
		return actor
	}

	if address := r.IP(); address != "" {
		actor.IPAddress = address
	}

	if agent := r.UserAgent(); agent != "" {
		actor.UserAgent = agent[:min(len(agent), 512)]
	}

	return actor
}

// AuditEntry is an action a user took that the employer must be able to show
// later.
type AuditEntry struct {
	// Action is what the user did: CREATE, UPDATE, DELETE, APPROVE, LOGIN,
	// LOGOUT, IMPORT, or EXPORT.
	Action string

	// EntityType is the kind of record the action touched.
	EntityType string

	// EntityID is the record the action touched.
	EntityID string

	// PreviousValue is the record before the action.
	PreviousValue any

	// NewValue is the record after the action.
	NewValue any
}

// Record writes an audit entry.
//
// The entry joins the transaction of the request that caused it, so an action
// and its record are committed or rolled back together.
func Record(ctx context.Context, actor AuditActor, entry AuditEntry) error {
	log := models.AuditLog{
		ID:             models.NewID(),
		OrganizationID: actor.OrganizationID,
		UserID:         actor.UserID,
		UserEmail:      actor.Email,
		Action:         entry.Action,
		EntityType:     entry.EntityType,
		EntityID:       entry.EntityID,
		CreatedAt:      time.Now().UTC(),
	}

	if previous, ok := jsonValue(entry.PreviousValue); ok {
		log.PreviousData = previous
	}

	if current, ok := jsonValue(entry.NewValue); ok {
		log.NewData = current
	}

	if actor.IPAddress != "" {
		address := actor.IPAddress
		log.IPAddress = &address
	}

	if actor.UserAgent != "" {
		agent := actor.UserAgent
		log.UserAgent = &agent
	}

	return model.Create(ctx, &log)
}

// jsonValue writes a value into the audit entry, with the sensitive fields
// redacted.
//
// The value is read as JSON first, so a record of the application and a plain
// map are treated the same way, and the fields of a record are redacted by
// their name.
func jsonValue(value any) (db.JSON[map[string]any], bool) {
	if value == nil {
		return db.JSON[map[string]any]{}, false
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return db.JSON[map[string]any]{}, false
	}

	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return db.JSON[map[string]any]{}, false
	}

	encoded, err = json.Marshal(redact(decoded, ""))
	if err != nil {
		return db.JSON[map[string]any]{}, false
	}

	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return db.JSON[map[string]any]{}, false
	}

	return db.NewJSON(fields), true
}

// redact replaces the value of every sensitive field of a record.
func redact(value any, key string) any {
	if key != "" && sensitiveKey.MatchString(strings.ToLower(strip(key))) {
		return redacted
	}

	switch typed := value.(type) {
	case map[string]any:
		redactedMap := make(map[string]any, len(typed))
		for entryKey, entryValue := range typed {
			redactedMap[entryKey] = redact(entryValue, entryKey)
		}

		return redactedMap
	case []any:
		redactedList := make([]any, len(typed))
		for index, item := range typed {
			redactedList[index] = redact(item, "")
		}

		return redactedList
	default:
		return value
	}
}

// strip removes the characters that are not letters or digits from a field
// name.
func strip(name string) string {
	var builder strings.Builder

	for _, character := range name {
		if character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' {
			builder.WriteRune(character)
		}
	}

	return builder.String()
}
