package services

import (
	"context"
	"time"

	"go.laravel.com/date"
)

// Manila is the statutory time zone of the Philippines.
//
// The documents, the validations, and the periods of this domain follow the
// civil calendar of Manila, never the zone of the server. The Philippines
// has observed no daylight-saving time since 1990, so the offset of eight
// hours is exact.
var Manila = loadManila()

// loadManila reads the time zone of the Philippines.
func loadManila() *time.Location {
	location, err := time.LoadLocation("Asia/Manila")
	if err != nil {
		return time.FixedZone("Asia/Manila", 8*60*60)
	}

	return location
}

// ManilaToday returns the civil date of today in Manila.
func ManilaToday(ctx context.Context) date.Date {
	return ManilaDate(date.Now(ctx))
}

// ManilaDate returns the civil date an instant falls on in Manila.
func ManilaDate(instant time.Time) date.Date {
	return date.Of(instant.In(Manila))
}

// ManilaYear returns the civil year an instant falls in, in Manila.
func ManilaYear(instant time.Time) int {
	return ManilaDate(instant).Year
}
