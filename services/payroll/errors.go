package payroll

import "errors"

// The errors the payroll computation reports.
var (
	// ErrNegativeTaxAmount means an annual taxable income or a withheld tax
	// was negative.
	ErrNegativeTaxAmount = errors.New("payroll: the annual taxable income and the withheld tax cannot be negative")

	// ErrMinimumWageEarnerNeedsReview means a minimum wage earner has
	// taxable compensation, which needs a manual tax review.
	ErrMinimumWageEarnerNeedsReview = errors.New("payroll: the taxable compensation of a minimum wage earner needs a manual tax review")

	// ErrIncompleteTaxTable means no bracket of the tax table holds an
	// amount, which would be a defect of the table.
	ErrIncompleteTaxTable = errors.New("payroll: the withholding table is incomplete")

	// ErrInvalidPaidLeaveDays means the paid leave of an employee is not a
	// non-negative multiple of half a day.
	ErrInvalidPaidLeaveDays = errors.New("payroll: the paid leave days must be a non-negative multiple of half a day")

	// ErrNegativeDeduction means a deduction was negative.
	ErrNegativeDeduction = errors.New("payroll: the deductions cannot be negative")

	// ErrInsufficientPay means the gross pay cannot cover the mandatory
	// deductions of a period.
	ErrInsufficientPay = errors.New("payroll: the gross pay cannot cover the mandatory deductions")

	// ErrNegativeBasicEarnings means the basic pay an employee really
	// earned was negative.
	ErrNegativeBasicEarnings = errors.New("payroll: the basic earnings of an employee cannot be negative")
)
