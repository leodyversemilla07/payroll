package payroll

import (
	"strings"
	"testing"
	"time"
)

// TestTheBiometricFileIsRead proves that the punches of a biometric file are
// read in the order of their instants.
func TestTheBiometricFileIsRead(t *testing.T) {
	content := strings.TrimSpace(`
Employee_ID,Timestamp,Punch_Type
EMP-2026-001,2026-08-25 08:55:00,CHECK_IN
EMP-2026-001,2026-08-25 18:05:00,CHECK_OUT
EMP-2026-002,2026-08-25 09:20:00,CHECK_IN
EMP-2026-002,2026-08-25 20:30:00,CHECK_OUT
`)

	punches, err := ParseBiometricCSV(content)
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	if len(punches) != 4 {
		t.Fatalf("the file holds %d punches, expected four", len(punches))
	}

	if punches[0].EmployeeNumber != "EMP-2026-001" {
		t.Fatalf("the first punch is of %q, expected the first employee", punches[0].EmployeeNumber)
	}

	if punches[0].PunchType != PunchCheckIn {
		t.Fatalf("the first punch is a %q, expected a check in", punches[0].PunchType)
	}

	// The clock of the device is Manila wall time: eight in the morning is
	// midnight of the same day in UTC.
	if punches[0].Timestamp.UTC().Format(time.RFC3339) != "2026-08-25T00:55:00Z" {
		t.Fatalf("the first punch is at %s, expected the instant of the legacy engine", punches[0].Timestamp.UTC())
	}
}

// TestThePunchesOfTheDayArePaired proves that the hours of the standard
// shift are measured.
func TestThePunchesOfTheDayArePaired(t *testing.T) {
	punches, err := ParseBiometricCSV(strings.TrimSpace(`
EMP-2026-001,2026-08-25 09:00:00,CHECK_IN
EMP-2026-001,2026-08-25 18:00:00,CHECK_OUT
`))
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	days, err := ProcessBiometricPunches(punches, DefaultStandardShift())
	if err != nil {
		t.Fatalf("the punches could not be processed: %s", err.Error())
	}

	if len(days) != 1 {
		t.Fatalf("the file holds %d days, expected one", len(days))
	}

	day := days[0]

	if day.EmployeeNumber != "EMP-2026-001" {
		t.Fatalf("the day is of %q, expected the employee of the file", day.EmployeeNumber)
	}

	if day.Date != "2026-08-25" {
		t.Fatalf("the day is the %s, expected the Manila date of the punches", day.Date)
	}

	// Nine hours of span and an hour of break are eight hours of work.
	if day.ActualWorkedMinutes != 480 {
		t.Fatalf("the employee worked %d minutes, expected 480", day.ActualWorkedMinutes)
	}

	if day.TardinessMinutes != 0 || day.UndertimeMinutes != 0 ||
		day.OvertimeMinutes != 0 || day.NightDiffMinutes != 0 {
		t.Fatalf("the day carries the minutes %d, %d, %d, and %d, expected none",
			day.TardinessMinutes, day.UndertimeMinutes, day.OvertimeMinutes, day.NightDiffMinutes)
	}

	if day.HasMissingPunch {
		t.Fatal("the day carries an anomaly, expected none")
	}
}

// TestTheTardinessTheOvertimeAndTheNightDifferentialAreMeasured proves that
// the shift of the employee is measured against the punches.
func TestTheTardinessTheOvertimeAndTheNightDifferentialAreMeasured(t *testing.T) {
	punches, err := ParseBiometricCSV(strings.TrimSpace(`
EMP-2026-003,2026-08-25 09:30:00,CHECK_IN
EMP-2026-003,2026-08-25 23:00:00,CHECK_OUT
`))
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	days, err := ProcessBiometricPunches(punches, DefaultStandardShift())
	if err != nil {
		t.Fatalf("the punches could not be processed: %s", err.Error())
	}

	day := days[0]

	if day.TardinessMinutes != 30 {
		t.Fatalf("the employee was %d minutes late, expected 30", day.TardinessMinutes)
	}

	if day.OvertimeMinutes != 300 {
		t.Fatalf("the employee worked %d minutes of overtime, expected 300", day.OvertimeMinutes)
	}

	if day.NightDiffMinutes != 60 {
		t.Fatalf("the employee worked %d minutes at night, expected 60", day.NightDiffMinutes)
	}
}

// TestTheMissingPunchIsAnAnomaly proves that a day with one punch is never
// an approval.
func TestTheMissingPunchIsAnAnomaly(t *testing.T) {
	punches, err := ParseBiometricCSV(strings.TrimSpace(`
EMP-2026-004,2026-08-25 08:50:00,CHECK_IN
`))
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	days, err := ProcessBiometricPunches(punches, DefaultStandardShift())
	if err != nil {
		t.Fatalf("the punches could not be processed: %s", err.Error())
	}

	if !days[0].HasMissingPunch {
		t.Fatal("the day carries no anomaly, expected the missing punch")
	}

	if !contains(days[0].Remarks, "Missing Clock-Out Punch") {
		t.Fatalf("the remarks are %v, expected the missing punch", days[0].Remarks)
	}
}

// TestThePunchesThatDoNotPairAreAnAnomaly proves that the ambiguous punches
// are never paired.
func TestThePunchesThatDoNotPairAreAnAnomaly(t *testing.T) {
	punches, err := ParseBiometricCSV(strings.TrimSpace(`
EMP-2026-005,2026-08-25 08:50:00,CHECK_IN
EMP-2026-005,2026-08-25 12:00:00,AUTO
EMP-2026-005,2026-08-25 18:00:00,CHECK_OUT
`))
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	days, err := ProcessBiometricPunches(punches, DefaultStandardShift())
	if err != nil {
		t.Fatalf("the punches could not be processed: %s", err.Error())
	}

	if !days[0].HasMissingPunch {
		t.Fatal("the day carries no anomaly, expected the ambiguous punches")
	}

	if days[0].TimeIn != nil || days[0].TimeOut != nil {
		t.Fatal("the ambiguous punches were paired, expected none")
	}
}

// TestTheCivilDateOfThePunchesIsManila proves that the civil date of a punch
// is the Manila date, whatever the offset of the instant.
func TestTheCivilDateOfThePunchesIsManila(t *testing.T) {
	punches, err := ParseBiometricCSV(strings.TrimSpace(`
EMP_001,2026-08-25T01:00:00Z,CHECK_IN
EMP_001,2026-08-25T10:00:00Z,CHECK_OUT
EMP_001,2026-08-26 09:00:00,CHECK_IN
EMP_001,2026-08-26 18:00:00,CHECK_OUT
`))
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	days, err := ProcessBiometricPunches(punches, DefaultStandardShift())
	if err != nil {
		t.Fatalf("the punches could not be processed: %s", err.Error())
	}

	if len(days) != 2 {
		t.Fatalf("the file holds %d days, expected two", len(days))
	}

	if days[0].Date != "2026-08-25" {
		t.Fatalf("the first day is the %s, expected the Manila date", days[0].Date)
	}

	if days[0].ActualWorkedMinutes != 480 {
		t.Fatalf("the employee worked %d minutes, expected 480", days[0].ActualWorkedMinutes)
	}

	if days[1].Date != "2026-08-26" {
		t.Fatalf("the second day is the %s, expected the Manila date", days[1].Date)
	}

	if days[1].UndertimeMinutes != 0 {
		t.Fatalf("the employee left %d minutes early, expected none", days[1].UndertimeMinutes)
	}
}

// TestTheTimestampsOfTheFileAreTheSameInstant proves that the timestamps of
// the file are read as instants.
func TestTheTimestampsOfTheFileAreTheSameInstant(t *testing.T) {
	for _, timestamp := range []string{
		"2026-08-25 09:00:00",
		"2026-08-25T09:00",
		"2026-08-25T09:00:00+08:00",
		"2026-08-25T01:00:00Z",
		"2026-08-24T21:00:00-04:00",
	} {
		punches, err := ParseBiometricCSV("EMP001," + timestamp + ",CHECK_IN")
		if err != nil {
			t.Fatalf("the timestamp %s could not be read: %s", timestamp, err.Error())
		}

		if len(punches) != 1 {
			t.Fatalf("the timestamp %s holds %d punches, expected one", timestamp, len(punches))
		}

		if punches[0].Timestamp.UTC().Format(time.RFC3339) != "2026-08-25T01:00:00Z" {
			t.Fatalf("the timestamp %s is at %s, expected the same instant", timestamp, punches[0].Timestamp.UTC())
		}
	}
}

// TestTheFileWithTheDateAndTheTimeInSeparateColumnsIsRead proves that the
// columns of the file are read as they are.
func TestTheFileWithTheDateAndTheTimeInSeparateColumnsIsRead(t *testing.T) {
	punches, err := ParseBiometricCSV(
		"ID,Date,Time,Type\nID001,2026-08-25,09:00:00,1\nID001,2026-08-25,18:00:00,2",
	)
	if err != nil {
		t.Fatalf("the biometric file could not be read: %s", err.Error())
	}

	if punches[0].Timestamp.UTC().Format(time.RFC3339) != "2026-08-25T01:00:00Z" {
		t.Fatalf("the first punch is at %s, expected the instant of the legacy engine", punches[0].Timestamp.UTC())
	}

	if punches[1].PunchType != PunchCheckOut {
		t.Fatalf("the second punch is a %q, expected a check out", punches[1].PunchType)
	}

	days, err := ProcessBiometricPunches(punches, DefaultStandardShift())
	if err != nil {
		t.Fatalf("the punches could not be processed: %s", err.Error())
	}

	if days[0].ActualWorkedMinutes != 480 {
		t.Fatalf("the employee worked %d minutes, expected 480", days[0].ActualWorkedMinutes)
	}
}

// TestTheMalformedRowIsRefused proves that a row that cannot be read stops
// the import: an attendance that was never read is never silently dropped.
func TestTheMalformedRowIsRefused(t *testing.T) {
	if _, err := ParseBiometricCSV("EMP001,2026-08-25,CHECK_IN"); err == nil {
		t.Fatal("the row of a date without a time was read, expected it to be refused")
	}

	if _, err := ParseBiometricCSV("EMP001,2026-08-25T09:00:00,SLEEP"); err == nil {
		t.Fatal("the row of an unknown punch was read, expected it to be refused")
	}

	if _, err := ParseBiometricCSV("EMP001,2026-02-30T09:00:00,CHECK_IN"); err == nil {
		t.Fatal("the row of an impossible date was read, expected it to be refused")
	}
}

// TestTheOvernightShiftIsRefused proves that the engine never measures a
// shift that crosses the night without an explicit pairing.
func TestTheOvernightShiftIsRefused(t *testing.T) {
	shift := DefaultStandardShift()
	shift.ExpectedTimeIn = "22:00"
	shift.ExpectedTimeOut = "06:00"

	if _, err := ProcessBiometricPunches(nil, shift); err == nil {
		t.Fatal("the overnight shift was measured, expected it to be refused")
	}
}

// contains reports whether the remarks hold the text.
func contains(remarks []string, text string) bool {
	for _, remark := range remarks {
		if remark == text {
			return true
		}
	}

	return false
}
