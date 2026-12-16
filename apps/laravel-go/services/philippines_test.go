package services_test

import (
	"testing"
	"time"

	"app/services"
)

func TestTheManilaDateIsTheCivilDateOfThePhilippines(t *testing.T) {
	// Half past midnight in Manila is still the previous day in UTC.
	instant := time.Date(2026, 1, 15, 16, 30, 0, 0, time.UTC)

	day := services.PhilippineDate(instant)

	if day.Year != 2026 || day.Month != time.January || day.Day != 16 {
		t.Fatalf("the Manila date is %s, expected 2026-01-16", day.String())
	}
}

func TestTheManilaYearIsTheCivilYearOfThePhilippines(t *testing.T) {
	instant := time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC)

	if year := services.PhilippineYear(instant); year != 2026 {
		t.Fatalf("the Manila year is %d, expected 2026", year)
	}
}
