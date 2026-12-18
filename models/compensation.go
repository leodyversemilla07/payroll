package models

import (
	"time"

	"go.laravel.com/model"
)

// AllowanceType is how an allowance is treated for tax.
type AllowanceType string

const (
	AllowanceTaxable         AllowanceType = "TAXABLE"
	AllowanceDeMinimis       AllowanceType = "DE_MINIMIS"
	AllowanceNonTaxableFixed AllowanceType = "NON_TAXABLE_FIXED"
)

// MarshalText writes the allowance type as the label the enum stores.
func (t AllowanceType) MarshalText() ([]byte, error) {
	return []byte(t), nil
}

// UnmarshalText reads an allowance type from the label the enum stores.
func (t *AllowanceType) UnmarshalText(text []byte) error {
	*t = AllowanceType(text)

	return nil
}

// DeMinimisCategory is the BIR de minimis ceiling an allowance falls under.
//
// The ceilings follow RR No. 2-98 as amended, latest by RR No. 29-2025, which
// took effect on January 6, 2026.
type DeMinimisCategory string

const (
	DeMinimisRiceSubsidy             DeMinimisCategory = "RICE_SUBSIDY"
	DeMinimisUniformClothing         DeMinimisCategory = "UNIFORM_CLOTHING"
	DeMinimisMedicalCashAllowance    DeMinimisCategory = "MEDICAL_CASH_ALLOWANCE"
	DeMinimisActualMedicalAssistance DeMinimisCategory = "ACTUAL_MEDICAL_ASSISTANCE"
	DeMinimisLaundryAllowance        DeMinimisCategory = "LAUNDRY_ALLOWANCE"
	DeMinimisDailyMealOvertime       DeMinimisCategory = "DAILY_MEAL_OVERTIME"
	DeMinimisAchievementAward        DeMinimisCategory = "ACHIEVEMENT_AWARD"
	DeMinimisGiftsChristmasMajor     DeMinimisCategory = "GIFTS_CHRISTMAS_MAJOR"
	DeMinimisOther                   DeMinimisCategory = "OTHER"
)

// MarshalText writes the de minimis category as the label the enum stores.
func (c DeMinimisCategory) MarshalText() ([]byte, error) {
	return []byte(c), nil
}

// UnmarshalText reads a de minimis category from the label the enum stores.
func (c *DeMinimisCategory) UnmarshalText(text []byte) error {
	*c = DeMinimisCategory(text)

	return nil
}

// Compensation is the pay of an employee. The amounts are Philippine
// centavos, the minor units of the peso, so no amount is ever a float. It
// maps the "Compensation" table the legacy Prisma schema owns.
type Compensation struct {
	model.Model

	ID                             string    `json:"id" db:"id"`
	EmployeeID                     string    `json:"employee_id" db:"employeeId"`
	BasicRateMonthlyCents          int64     `json:"basic_rate_monthly_cents" db:"basicRateMonthlyCents"`
	BasicRateDailyCents            int64     `json:"basic_rate_daily_cents" db:"basicRateDailyCents"`
	BasicRateHourlyCents           int64     `json:"basic_rate_hourly_cents" db:"basicRateHourlyCents"`
	IsTaxExempt                    bool      `json:"is_tax_exempt" db:"isTaxExempt,default"`
	CustomSSSDeductionCents        *int64    `json:"custom_sss_deduction_cents,omitempty" db:"customSssDeductionCents"`
	CustomPhilhealthDeductionCents *int64    `json:"custom_philhealth_deduction_cents,omitempty" db:"customPhilhealthDeductionCents"`
	CustomPagibigDeductionCents    *int64    `json:"custom_pagibig_deduction_cents,omitempty" db:"customPagibigDeductionCents"`
	EffectiveDate                  time.Time `json:"effective_date" db:"effectiveDate"`
	CreatedAt                      time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt                      time.Time `json:"updated_at" db:"updatedAt"`

	// Employee is the employee the pay belongs to.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (Compensation) TableName() string {
	return "Compensation"
}

// EmployeeAllowance is an extra amount an employee receives. It maps the
// "EmployeeAllowance" table the legacy Prisma schema owns.
type EmployeeAllowance struct {
	ID                string             `json:"id" db:"id"`
	EmployeeID        string             `json:"employee_id" db:"employeeId"`
	Name              string             `json:"name" db:"name"`
	Type              AllowanceType      `json:"type" db:"type"`
	DeMinimisCategory *DeMinimisCategory `json:"de_minimis_category,omitempty" db:"deMinimisCategory"`
	AmountCents       int64              `json:"amount_cents" db:"amountCents"`
	Frequency         string             `json:"frequency" db:"frequency"`
	IsActive          bool               `json:"is_active" db:"isActive"`
	CreatedAt         time.Time          `json:"created_at" db:"createdAt"`
	UpdatedAt         time.Time          `json:"updated_at" db:"updatedAt"`

	// Employee is the employee the allowance belongs to.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (EmployeeAllowance) TableName() string {
	return "EmployeeAllowance"
}
