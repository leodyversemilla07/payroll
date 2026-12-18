package payroll

import "math"

// PayBasis is how the employer pays an employee.
type PayBasis string

const (
	PayBasisMonthly PayBasis = "MONTHLY"
	PayBasisDaily   PayBasis = "DAILY"
	PayBasisHourly  PayBasis = "HOURLY"
)

// WorkDayDivisor is the number of working days a year the daily rate of a
// monthly employee is derived from.
type WorkDayDivisor int

const (
	// WorkDaysSixDaysPerWeek counts Monday to Saturday, without the Sundays.
	WorkDaysSixDaysPerWeek WorkDayDivisor = 313

	// WorkDaysFiveDaysPerWeek counts Monday to Friday, without the Saturdays
	// and Sundays.
	WorkDaysFiveDaysPerWeek WorkDayDivisor = 261

	// WorkDaysContinuousOperations counts every day of the year.
	WorkDaysContinuousOperations WorkDayDivisor = 365
)

// Rates are the derived rates of an employee.
type Rates struct {
	DailyRateCents  Centavos `json:"daily_rate_cents"`
	HourlyRateCents Centavos `json:"hourly_rate_cents"`
	MinuteRateCents Centavos `json:"minute_rate_cents"`
}

// DeriveRates returns the daily, hourly, and minute rates of an employee.
//
// A daily employee is paid an eighth of the daily rate per hour, and a
// monthly employee earns a daily rate of a twelfth of the monthly rate over
// the working days of the year.
func DeriveRates(compensation CompensationProfile) Rates {
	switch {
	case compensation.PayBasis == PayBasisDaily && compensation.DailyRateCents != 0:
		hourly := compensation.DailyRateCents / 8
		return Rates{
			DailyRateCents:  compensation.DailyRateCents,
			HourlyRateCents: hourly,
			MinuteRateCents: hourly / 60,
		}
	case compensation.PayBasis == PayBasisHourly && compensation.HourlyRateCents != 0:
		hourly := compensation.HourlyRateCents
		return Rates{
			DailyRateCents:  hourly * 8,
			HourlyRateCents: hourly,
			MinuteRateCents: hourly / 60,
		}
	}

	divisor := compensation.Divisor
	if divisor == 0 {
		divisor = WorkDaysFiveDaysPerWeek
	}

	annual := compensation.MonthlyBasicRateCents * 12
	daily := annual / Centavos(divisor)
	hourly := daily / 8

	return Rates{
		DailyRateCents:  daily,
		HourlyRateCents: hourly,
		MinuteRateCents: hourly / 60,
	}
}

// The exact DOLE premium multipliers, in basis points.
//
// A float cannot hold a value such as 1.69 or the monthly base-pay
// adjustment of 0.3 exactly, so every premium runs on integers.
type premiumBasisPoints struct {
	regularOT               int
	restDay                 int
	restDayOT               int
	specialHoliday          int
	specialHolidayOT        int
	specialHolidayRestDay   int
	specialHolidayRestDayOT int
	regularHoliday          int
	regularHolidayOT        int
	regularHolidayRestDay   int
	regularHolidayRestDayOT int
	regularHolidayUnworked  int
	nightDiff               int
}

// premiumBasisPointsFor returns the multipliers of a pay basis.
//
// A monthly salary already includes the first eight hours of base pay for
// rest days and holidays. A daily or hourly employee needs the full
// statutory rate.
func premiumBasisPointsFor(monthlyPaidBase bool) premiumBasisPoints {
	base := 0
	if monthlyPaidBase {
		base = 100
	}

	return premiumBasisPoints{
		regularOT:               125,
		restDay:                 130 - base,
		restDayOT:               169,
		specialHoliday:          130 - base,
		specialHolidayOT:        169,
		specialHolidayRestDay:   150 - base,
		specialHolidayRestDayOT: 195,
		regularHoliday:          200 - base,
		regularHolidayOT:        260,
		regularHolidayRestDay:   260 - base,
		regularHolidayRestDayOT: 338,
		regularHolidayUnworked:  100 - base,
		nightDiff:               10,
	}
}

// The denominators of the premium terms.
//
// A term is a rate times a number of minutes over sixty, times a multiplier
// over a hundred. A night differential layers a second ten percent factor on
// top, so those terms carry one more hundred.
const (
	singleDenominator Centavos = 6000
	nightDenominator  Centavos = 600000
)

// DolePremiums are the overtime, night differential, holiday, and rest-day
// premiums of a period.
type DolePremiums struct {
	OvertimePayCents     Centavos `json:"overtime_pay_cents"`
	NightDiffPayCents    Centavos `json:"night_diff_pay_cents"`
	HolidayPayCents      Centavos `json:"holiday_pay_cents"`
	RestDayPayCents      Centavos `json:"rest_day_pay_cents"`
	TotalPremiumPayCents Centavos `json:"total_premium_pay_cents"`
}

// CalculateDolePremiums returns the premiums of an attendance summary.
//
// Every term is an exact integer rational, and every premium category is
// rounded half up once.
func CalculateDolePremiums(hourlyRateCents Centavos, attendance AttendanceSummary, payBasis PayBasis) DolePremiums {
	bps := premiumBasisPointsFor(payBasis == PayBasisMonthly)

	singleTerm := func(hours float64, multiplier int) Centavos {
		return hourlyRateCents * toMinutes(hours) * Centavos(multiplier)
	}

	roundSingle := func(numerator Centavos) Centavos {
		return roundHalfUp(numerator, singleDenominator)
	}

	// Regular overtime, at a hundred and twenty-five percent.
	overtimePay := roundSingle(singleTerm(attendance.RegularOvertimeHours, bps.regularOT))

	// Rest-day work: a hundred and thirty percent for the first eight hours,
	// and a hundred and sixty-nine percent for the overtime.
	restDayPay := roundSingle(
		singleTerm(attendance.RestDayHours, bps.restDay) +
			singleTerm(attendance.RestDayOvertimeHours, bps.restDayOT),
	)

	// Special non-working and regular holidays. The unworked regular
	// holidays convert whole days to hours; a monthly employee already
	// received the base pay for them, so their multiplier is zero.
	holidayPay := roundSingle(
		singleTerm(attendance.SpecialHolidayHours, bps.specialHoliday) +
			singleTerm(attendance.SpecialHolidayOvertimeHours, bps.specialHolidayOT) +
			singleTerm(attendance.SpecialHolidayRestDayHours, bps.specialHolidayRestDay) +
			singleTerm(attendance.SpecialHolidayRestDayOvertimeHours, bps.specialHolidayRestDayOT) +
			singleTerm(attendance.RegularHolidayHours, bps.regularHoliday) +
			singleTerm(attendance.RegularHolidayUnworkedDays*8, bps.regularHolidayUnworked) +
			singleTerm(attendance.RegularHolidayOvertimeHours, bps.regularHolidayOT) +
			singleTerm(attendance.RegularHolidayRestDayHours, bps.regularHolidayRestDay) +
			singleTerm(attendance.RegularHolidayRestDayOvertimeHours, bps.regularHolidayRestDayOT),
	)

	// The night-shift differential is an extra ten percent for every hour
	// between ten at night and six in the morning. The overtime, rest-day,
	// and holiday night hours layer that factor on top of the full premium,
	// whatever the monthly base-pay adjustment is.
	nightSingle := func(hours float64) Centavos {
		return hourlyRateCents * toMinutes(hours) * Centavos(bps.nightDiff) * 100
	}

	nightLayered := func(hours float64, base int) Centavos {
		return hourlyRateCents * toMinutes(hours) * Centavos(base) * Centavos(bps.nightDiff)
	}

	nightDiffPay := roundHalfUp(
		nightSingle(attendance.RegularNightDiffHours)+
			nightLayered(attendance.OvertimeNightDiffHours, 125)+
			nightLayered(attendance.RestDayNightDiffHours, 130)+
			nightLayered(attendance.HolidayNightDiffHours, 200),
		nightDenominator,
	)

	return DolePremiums{
		OvertimePayCents:     overtimePay,
		NightDiffPayCents:    nightDiffPay,
		HolidayPayCents:      holidayPay,
		RestDayPayCents:      restDayPay,
		TotalPremiumPayCents: overtimePay + restDayPay + holidayPay + nightDiffPay,
	}
}

// toMinutes returns the whole minutes of a number of hours.
//
// The attendance hours arrive as minutes over sixty. Recovering the whole
// minutes keeps the production path, which holds integer minutes of the
// daily time records, exact.
func toMinutes(hours float64) Centavos {
	return Centavos(math.Round(hours * 60))
}
