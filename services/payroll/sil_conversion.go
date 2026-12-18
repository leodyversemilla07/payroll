package payroll

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The maximum number of tax-exempt monetized private-sector leave credits.
//
// RR No. 11-2018 allowed ten days; RR No. 29-2025, which took effect on
// January 6, 2026, raised it to twelve days per calendar year.
const BirMaxTaxExemptLeaveDays = 12

// ErrInvalidLeaveDays means the day counts of a leave monetization are not
// valid.
var ErrInvalidLeaveDays = errors.New("payroll: the leave days must be non-negative, at most 366, and hold at most two decimals")

// ErrInvalidLeaveRate means the daily rate of a leave monetization is
// negative.
var ErrInvalidLeaveRate = errors.New("payroll: the daily rate of a leave monetization cannot be negative")

// ErrMissingLeaveHistory means a leave monetization has no record of the
// leave the employee already monetized this year.
var ErrMissingLeaveHistory = errors.New("payroll: a leave monetization needs the leave days already monetized this year")

// The days of a leave count hold at most two decimals.
var leaveDaysPattern = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)

// SilConversionInput is the cash monetization of the unused leave of an
// employee.
type SilConversionInput struct {
	DailyRateCents Centavos

	// UnusedLeaveDays are the unused service incentive leave or vacation
	// leave days, such as 5, 10, or 15.
	UnusedLeaveDays float64

	// PriorMonetizedDaysInYear are the days the employee already monetized
	// this year. Without them the annual exemption cannot be assumed.
	PriorMonetizedDaysInYear *float64
}

// SilConversionResult is the cash monetization of the unused leave.
type SilConversionResult struct {
	DailyRateCents          Centavos `json:"daily_rate_cents"`
	UnusedLeaveDays         float64  `json:"unused_leave_days"`
	TotalMonetizedCashCents Centavos `json:"total_monetized_cash_cents"`
	TaxExemptDeMinimisCents Centavos `json:"tax_exempt_de_minimis_cents"`
	TaxablePortionCents     Centavos `json:"taxable_portion_cents"`
	Remarks                 string   `json:"remarks"`
}

// CalculateSilCashConversion returns the cash monetization of the unused
// service incentive leave, or vacation leave, of an employee.
func CalculateSilCashConversion(input SilConversionInput) (SilConversionResult, error) {
	if input.DailyRateCents < 0 {
		return SilConversionResult{}, ErrInvalidLeaveRate
	}

	priorDays := 0.0
	if input.PriorMonetizedDaysInYear != nil {
		priorDays = *input.PriorMonetizedDaysInYear
	}

	for _, days := range []float64{input.UnusedLeaveDays, priorDays} {
		if math.IsNaN(days) || math.IsInf(days, 0) || days < 0 || days > 366 || !leaveDaysPattern.MatchString(formatDays(days)) {
			return SilConversionResult{}, ErrInvalidLeaveDays
		}
	}

	if input.UnusedLeaveDays <= 0 || input.DailyRateCents <= 0 {
		return SilConversionResult{
			DailyRateCents:          input.DailyRateCents,
			UnusedLeaveDays:         0,
			TotalMonetizedCashCents: 0,
			TaxExemptDeMinimisCents: 0,
			TaxablePortionCents:     0,
			Remarks:                 "No leave days to monetize",
		}, nil
	}

	daysScaled := Centavos(math.Round(input.UnusedLeaveDays * 100))
	totalCash := input.DailyRateCents * daysScaled / 100

	remainingExemptDays := float64(BirMaxTaxExemptLeaveDays) - priorDays
	if remainingExemptDays < 0 {
		remainingExemptDays = 0
	}

	exemptDays := input.UnusedLeaveDays
	if exemptDays > remainingExemptDays {
		exemptDays = remainingExemptDays
	}

	taxableDays := input.UnusedLeaveDays - exemptDays
	if taxableDays < 0 {
		taxableDays = 0
	}

	exemptDaysScaled := Centavos(math.Round(exemptDays * 100))
	exemptCash := input.DailyRateCents * exemptDaysScaled / 100

	// Rounding a fractional split on its own loses a centavo. The total cash
	// is conserved, and the remaining centavo belongs to the taxable excess.
	taxablePortion := totalCash - exemptCash

	remarks := "Monetized " + formatDays(input.UnusedLeaveDays) + " day(s) at daily rate."
	if taxableDays > 0 {
		remarks += " " + formatDays(exemptDays) + " day(s) tax-exempt De Minimis; " +
			formatDays(taxableDays) + " day(s) excess over 12-day cap."
	} else {
		remarks += " 100% tax-exempt under BIR 12-day De Minimis cap."
	}

	return SilConversionResult{
		DailyRateCents:          input.DailyRateCents,
		UnusedLeaveDays:         input.UnusedLeaveDays,
		TotalMonetizedCashCents: totalCash,
		TaxExemptDeMinimisCents: exemptCash,
		TaxablePortionCents:     taxablePortion,
		Remarks:                 remarks,
	}, nil
}

// formatDays writes a number of days with at most two decimals, the way the
// legacy engine reads them.
func formatDays(days float64) string {
	text := strconv.FormatFloat(days, 'f', -1, 64)

	whole, fraction, found := strings.Cut(text, ".")
	if !found {
		return whole
	}

	if len(fraction) > 2 {
		fraction = fraction[:2]
	}

	return whole + "." + fraction
}
