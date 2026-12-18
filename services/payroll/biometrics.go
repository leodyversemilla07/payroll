package payroll

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The failures of the biometric engine.
var (
	// ErrBiometricRow means a row of the biometric file cannot be read.
	ErrBiometricRow = errors.New("biometrics: the row cannot be read")

	// ErrBiometricShift means the shift of the biometric engine is
	// impossible.
	ErrBiometricShift = errors.New("biometrics: the shift of the biometric engine is impossible")

	// ErrBiometricEmpty means the biometric file holds no punch.
	ErrBiometricEmpty = errors.New("biometrics: the biometric file holds no punch")
)

// PunchType is the kind of a punch of the employee.
type PunchType string

const (
	// PunchCheckIn is the punch of the arrival.
	PunchCheckIn PunchType = "CHECK_IN"

	// PunchCheckOut is the punch of the departure.
	PunchCheckOut PunchType = "CHECK_OUT"

	// PunchAuto is a punch without a kind: the engine pairs the punches of
	// the day by their order.
	PunchAuto PunchType = "AUTO"
)

// ShiftSchedule is the shift the biometric engine measures the punches
// against.
type ShiftSchedule struct {
	// ExpectedTimeIn is the expected arrival, as Manila wall time, "09:00".
	ExpectedTimeIn string

	// ExpectedTimeOut is the expected departure, as Manila wall time,
	// "18:00". Only the daytime shifts are measured.
	ExpectedTimeOut string

	// GracePeriodMinutes is the grace of the arrival, five minutes in the
	// standard shift.
	GracePeriodMinutes int

	// BreakDurationMinutes is the break inside the shift, sixty minutes in
	// the standard shift.
	BreakDurationMinutes int

	// NightDiffStartHour is the hour the night differential starts, ten in
	// the evening.
	NightDiffStartHour int

	// NightDiffEndHour is the hour the night differential ends, six in the
	// morning.
	NightDiffEndHour int
}

// DefaultStandardShift is the shift of the standard employee: nine in the
// morning, six in the evening, five minutes of grace, and an hour of break.
func DefaultStandardShift() ShiftSchedule {
	return ShiftSchedule{
		ExpectedTimeIn:       "09:00",
		ExpectedTimeOut:      "18:00",
		GracePeriodMinutes:   5,
		BreakDurationMinutes: 60,
		NightDiffStartHour:   22,
		NightDiffEndHour:     6,
	}
}

// BiometricPunch is one punch of the employee.
type BiometricPunch struct {
	// EmployeeNumber is the number the device wrote.
	EmployeeNumber string

	// Timestamp is the instant of the punch.
	Timestamp time.Time

	// PunchType is the kind of the punch.
	PunchType PunchType
}

// BiometricDay is the attendance of one day of one employee, as the
// biometric engine estimates it.
//
// The estimates are never an approval: the hours of a shift, the break, the
// classification of a holiday, and the anomalies of the punches are for the
// HR to review.
type BiometricDay struct {
	// EmployeeNumber is the number the device wrote.
	EmployeeNumber string

	// Date is the Manila civil date of the day, "2026-08-25".
	Date string

	// TimeIn is the arrival, and TimeOut the departure. They are empty when
	// the punches of the day do not pair.
	TimeIn  *time.Time
	TimeOut *time.Time

	// ActualWorkedMinutes is the time the employee worked, the break
	// deducted.
	ActualWorkedMinutes int

	// TardinessMinutes is the time the employee arrived late.
	TardinessMinutes int

	// UndertimeMinutes is the time the employee left early.
	UndertimeMinutes int

	// OvertimeMinutes is the time the employee worked past the shift.
	OvertimeMinutes int

	// NightDiffMinutes is the time the employee worked at night.
	NightDiffMinutes int

	// HasMissingPunch reports that the day holds an anomaly: a missing
	// punch, or punches that do not pair.
	HasMissingPunch bool

	// Remarks explain the anomalies and the estimates of the day.
	Remarks []string
}

// manilaOffset is the offset of the Philippines. The country has no daylight
// saving time, so the offset never drifts.
const manilaOffset = 8 * time.Hour

// biometricHeader matches the header of a biometric file.
var biometricHeader = regexp.MustCompile(`^(employee(?:[_ ]?(?:id|number))?|id)$`)

// biometricTimestamp matches a timestamp of a biometric file.
var biometricTimestamp = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2})(?::(\d{2})(?:\.(\d{1,3}))?)?(Z|[+-]\d{2}:\d{2})?$`)

// biometricDateOnly matches a date of a biometric file.
var biometricDateOnly = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// biometricShiftTime matches the time of a shift.
var biometricShiftTime = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// ParseBiometricCSV reads the punches of a biometric file.
//
// The clock values without an offset are Manila wall time; the values with an
// explicit offset are instants. A malformed row is refused: an attendance that
// was never read is never silently dropped.
func ParseBiometricCSV(content string) ([]BiometricPunch, error) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	punches := make([]BiometricPunch, 0, len(lines))

	for index, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		columns := biometricColumns(line)
		if len(columns) < 2 || len(columns) > 4 {
			return nil, biometricRowError(index)
		}

		employeeNumber := columns[0]
		timestamp := columns[1]

		// The header of the file is not a punch.
		if biometricHeader.MatchString(strings.ToLower(employeeNumber)) {
			continue
		}

		if employeeNumber == "" || timestamp == "" {
			return nil, biometricRowError(index)
		}

		third := ""
		if len(columns) > 2 {
			third = columns[2]
		}

		fourth := ""
		if len(columns) > 3 {
			fourth = columns[3]
		}

		// A file with the date and the time in separate columns carries the
		// kind of the punch in a fourth column.
		split := biometricDateOnly.MatchString(timestamp)
		if !split && len(columns) > 3 {
			return nil, biometricRowError(index)
		}

		stamp := timestamp
		if split {
			stamp = timestamp + "T" + third
		}

		instant, err := ParseBiometricTimestamp(stamp)
		if err != nil {
			return nil, biometricRowError(index)
		}

		kind := third
		if split {
			kind = fourth
		}

		punchType, err := biometricPunchType(kind)
		if err != nil {
			return nil, biometricRowError(index)
		}

		punches = append(punches, BiometricPunch{
			EmployeeNumber: employeeNumber,
			Timestamp:      instant,
			PunchType:      punchType,
		})
	}

	sort.SliceStable(punches, func(i, j int) bool {
		return punches[i].Timestamp.Before(punches[j].Timestamp)
	})

	return punches, nil
}

// ProcessBiometricPunches pairs the punches of the day and estimates the
// hours of the shift.
//
// The estimates are never an approval: the anomalies of the punches are for
// the HR to review.
func ProcessBiometricPunches(punches []BiometricPunch, shift ShiftSchedule) ([]BiometricDay, error) {
	inMinutes, err := biometricShiftMinutes(shift.ExpectedTimeIn)
	if err != nil {
		return nil, err
	}

	outMinutes, err := biometricShiftMinutes(shift.ExpectedTimeOut)
	if err != nil {
		return nil, err
	}

	if outMinutes <= inMinutes {
		return nil, fmt.Errorf("%w: the overnight shifts need an explicit pairing of the days", ErrBiometricShift)
	}

	if shift.GracePeriodMinutes < 0 ||
		shift.BreakDurationMinutes < 0 ||
		shift.NightDiffStartHour < 0 ||
		shift.NightDiffEndHour < 0 ||
		shift.NightDiffStartHour > 23 ||
		shift.NightDiffEndHour > 23 ||
		shift.NightDiffStartHour <= shift.NightDiffEndHour ||
		shift.BreakDurationMinutes >= outMinutes-inMinutes {
		return nil, fmt.Errorf("%w: the configuration of the shift is impossible", ErrBiometricShift)
	}

	type group struct {
		employeeNumber string
		date           string
		punches        []BiometricPunch
	}

	grouped := map[string]*group{}
	order := []string{}

	for _, punch := range punches {
		if punch.EmployeeNumber == "" || punch.Timestamp.IsZero() {
			return nil, fmt.Errorf("%w: the punches need a valid timestamp and an employee number", ErrBiometricShift)
		}

		day := punch.Timestamp.Add(manilaOffset).UTC().Format("2006-01-02")
		key := punch.EmployeeNumber + "\x00" + day

		existing, ok := grouped[key]
		if !ok {
			existing = &group{employeeNumber: punch.EmployeeNumber, date: day}
			grouped[key] = existing
			order = append(order, key)
		}

		existing.punches = append(existing.punches, punch)
	}

	days := make([]BiometricDay, 0, len(order))

	for _, key := range order {
		entry := grouped[key]

		remarks := []string{}

		var timeIn, timeOut *time.Time

		first := entry.punches[0]
		last := entry.punches[len(entry.punches)-1]

		switch {
		case len(entry.punches) == 1:
			if first.PunchType == PunchCheckOut {
				timeOut = &first.Timestamp
				remarks = append(remarks, "Missing Clock-In Punch")
			} else {
				timeIn = &first.Timestamp
				remarks = append(remarks, "Missing Clock-Out Punch")
			}
		default:
			in := first.Timestamp
			out := last.Timestamp

			if len(entry.punches) != 2 ||
				first.PunchType == PunchCheckOut ||
				last.PunchType == PunchCheckIn ||
				!out.After(in) {
				remarks = append(remarks, "Ambiguous or duplicate punches require manual reconciliation")
			} else {
				timeIn = &in
				timeOut = &out
			}
		}

		if timeIn == nil || timeOut == nil {
			days = append(days, BiometricDay{
				EmployeeNumber:  entry.employeeNumber,
				Date:            entry.date,
				TimeIn:          timeIn,
				TimeOut:         timeOut,
				HasMissingPunch: true,
				Remarks:         remarks,
			})

			continue
		}

		midnight := biometricMidnight(entry.date)

		expectedIn := midnight.Add(time.Duration(inMinutes) * time.Minute)
		expectedOut := midnight.Add(time.Duration(outMinutes) * time.Minute)

		tardiness := 0
		if late := timeIn.Sub(expectedIn); late > time.Duration(shift.GracePeriodMinutes)*time.Minute {
			tardiness = int(late / time.Minute)
			remarks = append(remarks, "Late by "+strconv.Itoa(tardiness)+"m")
		}

		undertime := 0
		if early := expectedOut.Sub(*timeOut); early > 0 {
			undertime = int(early / time.Minute)
			remarks = append(remarks, "Undertime: "+strconv.Itoa(undertime)+"m")
		}

		span := int(timeOut.Sub(*timeIn) / time.Minute)

		worked := span
		if span >= 300 {
			worked = max(0, span-shift.BreakDurationMinutes)
		}

		overtime := 0
		if extra := timeOut.Sub(expectedOut); extra >= 30*time.Minute {
			overtime = int(extra / time.Minute)
			remarks = append(remarks, "Overtime: "+fmt.Sprintf("%.1f", float64(overtime)/60)+" hrs")
		}

		nightDiff := 0
		nightStart := midnight.Add(time.Duration(shift.NightDiffStartHour) * time.Hour)
		nightEnd := midnight.Add(time.Duration(shift.NightDiffEndHour) * time.Hour)
		dayEnd := midnight.Add(24 * time.Hour)

		nightDiff = int((biometricOverlap(*timeIn, *timeOut, midnight, nightEnd) +
			biometricOverlap(*timeIn, *timeOut, nightStart, dayEnd)) / time.Minute)

		if nightDiff > 0 {
			remarks = append(remarks, "Night Diff: "+fmt.Sprintf("%.1f", float64(nightDiff)/60)+" hrs")
		}

		days = append(days, BiometricDay{
			EmployeeNumber:      entry.employeeNumber,
			Date:                entry.date,
			TimeIn:              timeIn,
			TimeOut:             timeOut,
			ActualWorkedMinutes: worked,
			TardinessMinutes:    tardiness,
			UndertimeMinutes:    undertime,
			OvertimeMinutes:     overtime,
			NightDiffMinutes:    nightDiff,
			Remarks:             remarks,
		})
	}

	return days, nil
}

// ParseBiometricTimestamp reads the instant of a punch.
//
// A timestamp without an offset is Manila wall time; the values with an
// offset are instants.
func ParseBiometricTimestamp(value string) (time.Time, error) {
	match := biometricTimestamp.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return time.Time{}, ErrBiometricRow
	}

	year, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	day, _ := strconv.Atoi(match[3])
	hour, _ := strconv.Atoi(match[4])
	minute, _ := strconv.Atoi(match[5])

	second := 0
	if match[6] != "" {
		second, _ = strconv.Atoi(match[6])
	}

	millisecond := 0
	if match[7] != "" {
		fraction := match[7] + strings.Repeat("0", 3-len(match[7]))
		millisecond, _ = strconv.Atoi(fraction)
	}

	if hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, ErrBiometricRow
	}

	if day < 1 || day > 31 || month < 1 || month > 12 {
		return time.Time{}, ErrBiometricRow
	}

	calendar := time.Date(year, time.Month(month), day, hour, minute, second, millisecond*int(time.Millisecond), time.UTC)
	if calendar.Year() != year || int(calendar.Month()) != month || calendar.Day() != day {
		return time.Time{}, ErrBiometricRow
	}

	offsetMinutes := int(manilaOffset / time.Minute)

	switch match[8] {
	case "":
	case "Z":
		offsetMinutes = 0
	default:
		hours, _ := strconv.Atoi(match[8][1:3])
		minutes, _ := strconv.Atoi(match[8][4:6])

		if hours > 14 || minutes > 59 || (hours == 14 && minutes != 0) {
			return time.Time{}, ErrBiometricRow
		}

		offsetMinutes = hours*60 + minutes
		if match[8][0] == '-' {
			offsetMinutes = -offsetMinutes
		}
	}

	return calendar.Add(-time.Duration(offsetMinutes) * time.Minute), nil
}

// biometricColumns reads the columns of a row of a biometric file.
func biometricColumns(line string) []string {
	parts := strings.Split(line, ",")

	columns := make([]string, 0, len(parts))

	for _, part := range parts {
		columns = append(columns, strings.Trim(strings.TrimSpace(part), `"'`))
	}

	return columns
}

// biometricPunchType reads the kind of a punch.
func biometricPunchType(value string) (PunchType, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "", "AUTO":
		return PunchAuto, nil
	case "1", "CHECK_IN":
		return PunchCheckIn, nil
	case "2", "CHECK_OUT":
		return PunchCheckOut, nil
	default:
		return "", ErrBiometricRow
	}
}

// biometricShiftMinutes reads the minutes of a time of a shift.
func biometricShiftMinutes(value string) (int, error) {
	if !biometricShiftTime.MatchString(value) {
		return 0, fmt.Errorf("%w: the times of the shift must be Manila HH:mm values", ErrBiometricShift)
	}

	hours, _ := strconv.Atoi(value[:2])
	minutes, _ := strconv.Atoi(value[3:5])

	return hours*60 + minutes, nil
}

// biometricMidnight returns the midnight of a Manila civil date.
func biometricMidnight(day string) time.Time {
	parsed, err := time.ParseInLocation("2006-01-02", day, time.FixedZone("UTC+8", int(manilaOffset/time.Second)))
	if err != nil {
		return time.Time{}
	}

	return parsed
}

// biometricOverlap returns the minutes two spans share.
func biometricOverlap(from, to, start, end time.Time) time.Duration {
	begin := from
	if start.After(begin) {
		begin = start
	}

	finish := to
	if end.Before(finish) {
		finish = end
	}

	if !finish.After(begin) {
		return 0
	}

	return finish.Sub(begin)
}

// biometricRowError explains that a row of the biometric file cannot be
// read.
func biometricRowError(index int) error {
	return fmt.Errorf(
		"%w: line %d needs an employee number, a valid YYYY-MM-DD timestamp, and a CHECK_IN, CHECK_OUT, or AUTO punch type",
		ErrBiometricRow,
		index+1,
	)
}
