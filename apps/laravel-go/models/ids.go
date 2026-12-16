package models

import "uuid"

// NewID returns the identifier a new record carries.
//
// The legacy schema stores identifiers as text, so the models keep them in
// strings. The identifiers are version 7 UUIDs, which sort by creation time
// and keep the indexes of the text columns in order.
func NewID() string {
	return uuid.NewV7().String()
}
