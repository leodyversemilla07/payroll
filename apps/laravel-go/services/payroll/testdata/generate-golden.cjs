// The generator of the golden fixtures of the payroll engine.
//
// The legacy TypeScript engine is the oracle: it has run every payroll of the
// employer so far. This script runs it over a wide range of inputs and writes
// the results next to the Go implementation, so the Go tests can prove they
// agree with the engine they replace.
//
// Run it from the repository root:
//
//	node apps/laravel-go/services/payroll/testdata/generate-golden.js
//
// It needs the legacy engine to be built first:
//
//	pnpm --filter @workspace/payroll-engine build
const { writeFileSync } = require('node:fs');
const { join } = require('node:path');

const engine = require('../../../../../packages/payroll-engine/dist/index.js');

const salaries = [
    0, 100, 524999, 525000, 525001, 574999, 575000, 1_000_000, 1_500_000, 2_000_000, 2_000_001, 3_475_000, 3_475_001,
    10_000_000, 34_750_000, 35_000_000, 100_000_000, 1_234_567, 9_999_999, 12_345_678,
];

const taxableAmounts = [
    0, 1, 99, 100, 1_041_699, 1_041_700, 1_041_701, 1_666_699, 1_666_700, 1_666_701, 3_333_299, 3_333_300, 3_333_301,
    8_333_299, 8_333_300, 8_333_301, 33_333_299, 33_333_300, 33_333_301, 100_000_000, 1_000_000_000,
];

const annualAmounts = [
    0, 24_999_999, 25_000_000, 25_000_001, 40_000_000, 40_000_001, 80_000_000, 80_000_001, 200_000_000, 200_000_001,
    800_000_000, 800_000_001, 2_000_000_000,
];

const allowanceSets = [
    [],
    [{ amountCents: 100000, isTaxable: true }],
    [{ amountCents: 100000, isTaxable: false }],
    [{ amountCents: 300000, isTaxable: false, deMinimisCategory: 'RICE_SUBSIDY' }],
    [
        { amountCents: 300000, isTaxable: false, deMinimisCategory: 'RICE_SUBSIDY' },
        { amountCents: 100000, isTaxable: false, deMinimisCategory: 'RICE_SUBSIDY' },
    ],
    [{ amountCents: 100000, isTaxable: false, deMinimisCategory: 'UNIFORM_CLOTHING' }],
    [{ amountCents: 500000, isTaxable: false, deMinimisCategory: 'GIFTS_CHRISTMAS_MAJOR' }],
    [{ amountCents: 100000, isTaxable: false, deMinimisCategory: 'OTHER' }],
    [
        { amountCents: 100000, isTaxable: true },
        { amountCents: 200000, isTaxable: false, deMinimisCategory: 'LAUNDRY_ALLOWANCE' },
    ],
];

function stringOf(value) {
    return value.toString();
}

const golden = {
    generated_from: 'packages/payroll-engine (TypeScript oracle)',
    withholding_tax: [],
    annual_tax: [],
    tax_reconciliation: [],
    sss: [],
    philhealth: [],
    pagibig: [],
    allowances: [],
    money: [],
    payroll_scenarios: [],
    sil_conversions: [],
    final_pays: [],
    thirteenth_month: [],
    bir_2316: [],
    bir_1604c: [],
    dole_report: [],
};

for (const amount of taxableAmounts) {
    for (const semiMonthly of [true, false]) {
        for (const minimumWageEarner of [false, true]) {
            golden.withholding_tax.push({
                taxable_compensation_cents: stringOf(amount),
                is_semi_monthly: semiMonthly,
                is_minimum_wage_earner: minimumWageEarner,
                tax_cents: stringOf(engine.calculateWithholdingTax(BigInt(amount), semiMonthly, minimumWageEarner)),
            });
        }
    }
}

for (const taxable of annualAmounts) {
    for (const withheld of [0, 1_000_000, 5_000_000]) {
        const result = engine.annualizeTax(BigInt(taxable), BigInt(withheld));

        golden.annual_tax.push({
            total_annual_taxable_cents: stringOf(taxable),
            total_tax_withheld_cents: stringOf(withheld),
            total_annual_tax_due_cents: stringOf(result.totalAnnualTaxDueCents),
            tax_adjustment_cents: stringOf(result.taxAdjustmentCents),
        });
    }
}

for (const [adjustment, settled, recorded] of [
    [0, 0, false],
    [0, 0, true],
    [100, 0, false],
    [100, 100, false],
    [100, 100, true],
    [100, 50, true],
    [-100, 0, false],
    [-100, -100, true],
]) {
    const result = engine.reconcileTaxAdjustment(BigInt(adjustment), BigInt(settled), recorded);

    golden.tax_reconciliation.push({
        annual_adjustment_cents: stringOf(adjustment),
        settled_adjustment_cents: stringOf(settled),
        has_recorded_settlement: recorded,
        remaining_difference_cents: stringOf(result.remainingDifferenceCents),
        is_settled: result.isSettled,
        reconciliation_status: result.reconciliationStatus,
    });
}

for (const salary of salaries) {
    const sss = engine.calculateSssContribution(BigInt(salary));

    golden.sss.push({
        monthly_salary_cents: stringOf(salary),
        employee_share_cents: stringOf(sss.employeeShareCents),
        employer_share_cents: stringOf(sss.employerShareCents),
        ec_share_cents: stringOf(sss.ecShareCents),
        wisp_employee_cents: stringOf(sss.wispEmployeeCents),
        wisp_employer_cents: stringOf(sss.wispEmployerCents),
        total_cents: stringOf(sss.totalCents),
    });
}

for (const salary of salaries) {
    const philhealth = engine.calculatePhilhealthContribution(BigInt(salary));

    golden.philhealth.push({
        monthly_salary_cents: stringOf(salary),
        employee_share_cents: stringOf(philhealth.employeeShareCents),
        employer_share_cents: stringOf(philhealth.employerShareCents),
        total_cents: stringOf(philhealth.totalCents),
    });
}

for (const salary of salaries) {
    for (const custom of [0, 1, 20000, 50000]) {
        const pagibig = engine.calculatePagibigContribution(BigInt(salary), BigInt(custom));

        golden.pagibig.push({
            monthly_salary_cents: stringOf(salary),
            custom_employee_deduction_cents: stringOf(custom),
            employee_share_cents: stringOf(pagibig.employeeShareCents),
            employer_share_cents: stringOf(pagibig.employerShareCents),
            total_cents: stringOf(pagibig.totalCents),
        });
    }
}

for (const allowances of allowanceSets) {
    for (const semiMonthly of [true, false]) {
        const result = engine.evaluateAllowances(
            allowances.map((allowance) => ({
                name: 'allowance',
                amountCents: BigInt(allowance.amountCents),
                isTaxable: allowance.isTaxable,
                deMinimisCategory: allowance.deMinimisCategory,
            })),
            semiMonthly,
        );

        golden.allowances.push({
            allowances: allowances.map((allowance) => ({
                amount_cents: stringOf(allowance.amountCents),
                is_taxable: allowance.isTaxable,
                de_minimis_category: allowance.deMinimisCategory ?? null,
            })),
            is_semi_monthly: semiMonthly,
            taxable_allowances_cents: stringOf(result.taxableAllowancesCents),
            non_taxable_allowances_cents: stringOf(result.nonTaxableAllowancesCents),
            de_minimis_excess_taxable_cents: stringOf(result.deMinimisExcessTaxableCents),
        });
    }
}

for (const amount of [0, 1, 99, 100, 101, 1234, 999999, 1000000, 123456789, -1, -99, -100, -1234]) {
    golden.money.push({
        cents: stringOf(amount),
        pesos: engine.formatCentavosToPesos(BigInt(amount)),
        grouped: engine.formatCentavosGrouped(BigInt(amount)),
    });
}

// The payroll scenarios exercise the whole calculation: the rates, the base
// pay, the timekeeping deductions, the premiums, the allowances, the
// statutory contributions, the tax, the loans, and the net pay.
const scenarios = [
    {
        name: 'monthly-first-cutoff',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 4500000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 30,
            undertime_minutes: 15,
            absent_days: 0,
            regular_overtime_hours: 6,
            regular_night_diff_hours: 8,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 0,
    },
    {
        name: 'monthly-second-cutoff',
        cutoff_type: 'SECOND_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 4500000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 1,
            regular_overtime_hours: 3,
            holiday_night_diff_hours: 2,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 50000,
    },
    {
        name: 'monthly-single',
        cutoff_type: 'MONTHLY_SINGLE',
        schedule: {
            deduct_sss_in: 'MONTHLY_SINGLE',
            deduct_philhealth_in: 'MONTHLY_SINGLE',
            deduct_pagibig_in: 'MONTHLY_SINGLE',
            deduct_tax_in: 'MONTHLY_SINGLE',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 3000000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 208,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 0,
            rest_day_hours: 8,
            rest_day_overtime_hours: 2,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 0,
    },
    {
        name: 'monthly-first-cutoff-deduction',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'FIRST_CUTOFF',
            deduct_philhealth_in: 'FIRST_CUTOFF',
            deduct_pagibig_in: 'FIRST_CUTOFF',
            deduct_tax_in: 'FIRST_CUTOFF',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 2500000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 10,
            undertime_minutes: 0,
            absent_days: 0,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 0,
    },
    {
        name: 'daily-with-holidays',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'DAILY',
            daily_rate_cents: 100000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 80,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 1,
            paid_leave_days: 2.5,
            special_holiday_hours: 8,
            special_holiday_rest_day_hours: 4,
            regular_holiday_unworked_days: 1,
            regular_holiday_overtime_hours: 2,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 0,
    },
    {
        name: 'hourly-with-loans',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'HOURLY',
            hourly_rate_cents: 15000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 96,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 0,
            paid_leave_days: 1.5,
            overtime_night_diff_hours: 3,
        },
        allowances: [],
        loans: [
            { loan_id: 'loan-1', name: 'Salary loan', amount_cents: 500000 },
            { loan_id: 'loan-2', name: 'Emergency loan', amount_cents: 200000 },
        ],
        other_deductions_cents: 10000,
    },
    {
        name: 'minimum-wage-earner',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 1500000,
            divisor: 261,
            is_minimum_wage_earner: true,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 0,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 0,
    },
    {
        name: 'allowances-and-bucket',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 5000000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 0,
        },
        allowances: [
            { amount_cents: 300000, is_taxable: true },
            { amount_cents: 400000, is_taxable: false, de_minimis_category: 'RICE_SUBSIDY' },
            { amount_cents: 100000, is_taxable: false },
        ],
        loans: [],
        other_deductions_cents: 0,
        ytd_other_benefits_cents: 8000000,
        period_bonuses_cents: 1000000,
    },
    {
        name: 'second-cutoff-reconciliation',
        cutoff_type: 'SECOND_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 6000000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 0,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 0,
        prior_monthly_taxable_income_cents: 2500000,
        prior_monthly_tax_withheld_cents: 150000,
    },
    {
        name: 'insufficient-pay',
        cutoff_type: 'FIRST_CUTOFF',
        schedule: {
            deduct_sss_in: 'SPLIT_EQUAL',
            deduct_philhealth_in: 'SPLIT_EQUAL',
            deduct_pagibig_in: 'SPLIT_EQUAL',
            deduct_tax_in: 'SPLIT_EQUAL',
        },
        compensation: {
            pay_basis: 'MONTHLY',
            monthly_basic_rate_cents: 100000,
            divisor: 261,
            is_minimum_wage_earner: false,
        },
        attendance: {
            regular_hours_worked: 104,
            tardiness_minutes: 0,
            undertime_minutes: 0,
            absent_days: 0,
        },
        allowances: [],
        loans: [],
        other_deductions_cents: 500000,
    },
];

for (const scenario of scenarios) {
    let result = null;
    let error = null;

    try {
        result = engine.calculatePhilippinePayroll({
            cutoffType: scenario.cutoff_type,
            schedule: {
                deductSssIn: scenario.schedule.deduct_sss_in,
                deductPhilhealthIn: scenario.schedule.deduct_philhealth_in,
                deductPagibigIn: scenario.schedule.deduct_pagibig_in,
                deductTaxIn: scenario.schedule.deduct_tax_in,
            },
            compensation: {
                payBasis: scenario.compensation.pay_basis,
                monthlyBasicRateCents: BigInt(scenario.compensation.monthly_basic_rate_cents ?? 0),
                dailyRateCents: scenario.compensation.daily_rate_cents
                    ? BigInt(scenario.compensation.daily_rate_cents)
                    : undefined,
                hourlyRateCents: scenario.compensation.hourly_rate_cents
                    ? BigInt(scenario.compensation.hourly_rate_cents)
                    : undefined,
                divisor: scenario.compensation.divisor,
                isMinimumWageEarner: scenario.compensation.is_minimum_wage_earner,
            },
            attendance: {
                regularHoursWorked: scenario.attendance.regular_hours_worked,
                tardinessMinutes: scenario.attendance.tardiness_minutes,
                undertimeMinutes: scenario.attendance.undertime_minutes,
                absentDays: scenario.attendance.absent_days,
                paidLeaveDays: scenario.attendance.paid_leave_days,
                regularOvertimeHours: scenario.attendance.regular_overtime_hours ?? 0,
                restDayHours: scenario.attendance.rest_day_hours ?? 0,
                restDayOvertimeHours: scenario.attendance.rest_day_overtime_hours ?? 0,
                specialHolidayHours: scenario.attendance.special_holiday_hours ?? 0,
                specialHolidayOvertimeHours: scenario.attendance.special_holiday_overtime_hours ?? 0,
                specialHolidayRestDayHours: scenario.attendance.special_holiday_rest_day_hours ?? 0,
                specialHolidayRestDayOvertimeHours: scenario.attendance.special_holiday_rest_day_overtime_hours ?? 0,
                regularHolidayHours: scenario.attendance.regular_holiday_hours ?? 0,
                regularHolidayOvertimeHours: scenario.attendance.regular_holiday_overtime_hours ?? 0,
                regularHolidayUnworkedDays: scenario.attendance.regular_holiday_unworked_days ?? 0,
                regularHolidayRestDayHours: scenario.attendance.regular_holiday_rest_day_hours ?? 0,
                regularHolidayRestDayOvertimeHours: scenario.attendance.regular_holiday_rest_day_overtime_hours ?? 0,
                regularNightDiffHours: scenario.attendance.regular_night_diff_hours ?? 0,
                overtimeNightDiffHours: scenario.attendance.overtime_night_diff_hours ?? 0,
                restDayNightDiffHours: scenario.attendance.rest_day_night_diff_hours ?? 0,
                holidayNightDiffHours: scenario.attendance.holiday_night_diff_hours ?? 0,
            },
            allowances: scenario.allowances.map((allowance) => ({
                name: 'allowance',
                amountCents: BigInt(allowance.amount_cents),
                isTaxable: allowance.is_taxable,
                deMinimisCategory: allowance.de_minimis_category,
            })),
            loans: scenario.loans.map((loan) => ({
                loanId: loan.loan_id,
                name: loan.name,
                amountCents: BigInt(loan.amount_cents),
            })),
            otherDeductionsCents: BigInt(scenario.other_deductions_cents),
            ytdOtherBenefitsCents:
                scenario.ytd_other_benefits_cents !== undefined ? BigInt(scenario.ytd_other_benefits_cents) : undefined,
            periodBonusesCents:
                scenario.period_bonuses_cents !== undefined ? BigInt(scenario.period_bonuses_cents) : undefined,
            priorMonthlyTaxableIncomeCents:
                scenario.prior_monthly_taxable_income_cents !== undefined
                    ? BigInt(scenario.prior_monthly_taxable_income_cents)
                    : undefined,
            priorMonthlyTaxWithheldCents:
                scenario.prior_monthly_tax_withheld_cents !== undefined
                    ? BigInt(scenario.prior_monthly_tax_withheld_cents)
                    : undefined,
        });
    } catch (caught) {
        error = caught.constructor.name;
    }

    const entry = { name: scenario.name, error };

    if (result) {
        entry.result = {
            daily_rate_cents: stringOf(result.dailyRateCents),
            hourly_rate_cents: stringOf(result.hourlyRateCents),
            minute_rate_cents: stringOf(result.minuteRateCents),
            basic_pay_for_period_cents: stringOf(result.basicPayForPeriodCents),
            paid_leave_pay_cents: stringOf(result.paidLeavePayCents),
            tardiness_deduction_cents: stringOf(result.tardinessDeductionCents),
            undertime_deduction_cents: stringOf(result.undertimeDeductionCents),
            absence_deduction_cents: stringOf(result.absenceDeductionCents),
            net_basic_pay_cents: stringOf(result.netBasicPayCents),
            overtime_pay_cents: stringOf(result.overtimePayCents),
            night_diff_pay_cents: stringOf(result.nightDiffPayCents),
            holiday_pay_cents: stringOf(result.holidayPayCents),
            rest_day_pay_cents: stringOf(result.restDayPayCents),
            total_premium_pay_cents: stringOf(result.totalPremiumPayCents),
            taxable_allowances_cents: stringOf(result.taxableAllowancesCents),
            non_taxable_allowances_cents: stringOf(result.nonTaxableAllowancesCents),
            de_minimis_excess_taxable_cents: stringOf(result.deMinimisExcessTaxableCents),
            ytd_other_benefits_total_cents: stringOf(result.ytdOtherBenefitsTotalCents),
            gross_pay_cents: stringOf(result.grossPayCents),
            sss_employee_cents: stringOf(result.sssContribution.employeeShareCents),
            sss_employer_cents: stringOf(result.sssContribution.employerShareCents),
            sss_total_cents: stringOf(result.sssContribution.totalCents),
            philhealth_employee_cents: stringOf(result.philhealthContribution.employeeShareCents),
            philhealth_employer_cents: stringOf(result.philhealthContribution.employerShareCents),
            philhealth_total_cents: stringOf(result.philhealthContribution.totalCents),
            pagibig_employee_cents: stringOf(result.pagibigContribution.employeeShareCents),
            pagibig_employer_cents: stringOf(result.pagibigContribution.employerShareCents),
            pagibig_total_cents: stringOf(result.pagibigContribution.totalCents),
            total_statutory_employee_cents: stringOf(result.totalStatutoryEmployeeCents),
            total_statutory_employer_cents: stringOf(result.totalStatutoryEmployerCents),
            taxable_income_cents: stringOf(result.taxableIncomeCents),
            withholding_tax_cents: stringOf(result.withholdingTaxCents),
            applied_loan_deductions: result.appliedLoanDeductions.map((loan) => ({
                loan_id: loan.loanId,
                amount_cents: stringOf(loan.amountCents),
            })),
            loan_deductions_cents: stringOf(result.loanDeductionsCents),
            other_deductions_cents: stringOf(result.otherDeductionsCents),
            total_deductions_cents: stringOf(result.totalDeductionsCents),
            net_pay_cents: stringOf(result.netPayCents),
            thirteenth_month_accrual_cents: stringOf(result.thirteenthMonthAccrualCents),
        };
    }

    golden.payroll_scenarios.push(entry);
}

// The leave monetization cases cover the tax-exempt ceiling of twelve days
// and the excess that spills into the taxable compensation.
for (const [dailyRate, unusedDays, priorDays] of [
    [100000, 5, 0],
    [100000, 15, 0],
    [100000, 15, 12],
    [100000, 2.5, 3],
    [0, 5, 0],
    [100000, 0, 0],
]) {
    const result = engine.calculateSilCashConversion({
        dailyRateCents: BigInt(dailyRate),
        unusedLeaveDays: unusedDays,
        priorMonetizedDaysInYear: priorDays,
    });

    golden.sil_conversions.push({
        daily_rate_cents: stringOf(dailyRate),
        unused_leave_days: unusedDays,
        prior_monetized_days_in_year: priorDays,
        total_monetized_cash_cents: stringOf(result.totalMonetizedCashCents),
        tax_exempt_de_minimis_cents: stringOf(result.taxExemptDeMinimisCents),
        taxable_portion_cents: stringOf(result.taxablePortionCents),
        remarks: result.remarks,
    });
}

// The final pay cases cover every separation type, the retirement benefit,
// and the year-end tax settlement.
const finalPays = [
    {
        name: 'resignation',
        separation_type: 'RESIGNATION',
        monthly_basic_rate_cents: 4500000,
        daily_rate_cents: 20689,
        years_of_service: 3.5,
        unpaid_days_worked_in_last_period: 8,
        total_ytd_basic_earned_cents: 54000000,
        unused_leave_days: 5,
        prior_monetized_leave_days_in_year: 0,
        ytd_taxable_compensation_cents: 52000000,
        total_ytd_tax_withheld_cents: 8000000,
        settled_tax_adjustment_cents: 0,
        thirteenth_month_already_paid_cents: 0,
        ytd_other_benefits_cents: 0,
        is_minimum_wage_earner: false,
        outstanding_loan_balance_cents: 500000,
    },
    {
        name: 'redundancy',
        separation_type: 'REDUNDANCY',
        monthly_basic_rate_cents: 6000000,
        daily_rate_cents: 27586,
        years_of_service: 5,
        unpaid_days_worked_in_last_period: 12,
        total_ytd_basic_earned_cents: 72000000,
        unused_leave_days: 10,
        prior_monetized_leave_days_in_year: 2,
        ytd_taxable_compensation_cents: 70000000,
        total_ytd_tax_withheld_cents: 12000000,
        settled_tax_adjustment_cents: 0,
        thirteenth_month_already_paid_cents: 0,
        ytd_other_benefits_cents: 0,
        is_minimum_wage_earner: false,
        outstanding_loan_balance_cents: 0,
    },
    {
        name: 'retrenchment',
        separation_type: 'RETRENCHMENT',
        monthly_basic_rate_cents: 3000000,
        daily_rate_cents: 13793,
        years_of_service: 2,
        unpaid_days_worked_in_last_period: 0,
        total_ytd_basic_earned_cents: 36000000,
        unused_leave_days: 0,
        prior_monetized_leave_days_in_year: 0,
        ytd_taxable_compensation_cents: 36000000,
        total_ytd_tax_withheld_cents: 4000000,
        settled_tax_adjustment_cents: 0,
        thirteenth_month_already_paid_cents: 3000000,
        ytd_other_benefits_cents: 3000000,
        is_minimum_wage_earner: false,
        outstanding_loan_balance_cents: 0,
    },
    {
        name: 'retirement',
        separation_type: 'RETIREMENT',
        monthly_basic_rate_cents: 8000000,
        daily_rate_cents: 36781,
        years_of_service: 20,
        unpaid_days_worked_in_last_period: 15,
        total_ytd_basic_earned_cents: 96000000,
        unused_leave_days: 12,
        prior_monetized_leave_days_in_year: 0,
        ytd_taxable_compensation_cents: 94000000,
        total_ytd_tax_withheld_cents: 18000000,
        settled_tax_adjustment_cents: 0,
        thirteenth_month_already_paid_cents: 0,
        ytd_other_benefits_cents: 0,
        is_minimum_wage_earner: false,
        outstanding_loan_balance_cents: 0,
        retiree_age: 65,
        is_repeat_retirement_claim: false,
        retirement_benefit_tax_treatment: 'EXEMPT',
    },
    {
        name: 'disease',
        separation_type: 'DISEASE',
        monthly_basic_rate_cents: 2500000,
        daily_rate_cents: 11494,
        years_of_service: 1,
        unpaid_days_worked_in_last_period: 4,
        total_ytd_basic_earned_cents: 30000000,
        unused_leave_days: 3,
        prior_monetized_leave_days_in_year: 0,
        ytd_taxable_compensation_cents: 28000000,
        total_ytd_tax_withheld_cents: 2000000,
        settled_tax_adjustment_cents: 0,
        thirteenth_month_already_paid_cents: 0,
        ytd_other_benefits_cents: 0,
        is_minimum_wage_earner: false,
        outstanding_loan_balance_cents: 100000,
    },
];

for (const scenario of finalPays) {
    let result = null;
    let error = null;

    try {
        result = engine.calculateFinalPay({
            separationType: scenario.separation_type,
            monthlyBasicRateCents: BigInt(scenario.monthly_basic_rate_cents),
            dailyRateCents: BigInt(scenario.daily_rate_cents),
            yearsOfService: scenario.years_of_service,
            unpaidDaysWorkedInLastPeriod: scenario.unpaid_days_worked_in_last_period,
            totalYtdBasicEarnedCents: BigInt(scenario.total_ytd_basic_earned_cents),
            unusedLeaveDays: scenario.unused_leave_days,
            priorMonetizedLeaveDaysInYear: scenario.prior_monetized_leave_days_in_year,
            ytdTaxableCompensationCents: BigInt(scenario.ytd_taxable_compensation_cents),
            totalYtdTaxWithheldCents: BigInt(scenario.total_ytd_tax_withheld_cents),
            settledTaxAdjustmentCents: BigInt(scenario.settled_tax_adjustment_cents),
            thirteenthMonthAlreadyPaidCents: BigInt(scenario.thirteenth_month_already_paid_cents),
            ytdOtherBenefitsCents: BigInt(scenario.ytd_other_benefits_cents),
            isMinimumWageEarner: scenario.is_minimum_wage_earner,
            outstandingLoanBalanceCents: BigInt(scenario.outstanding_loan_balance_cents),
            retireeAge: scenario.retiree_age,
            isRepeatRetirementClaim: scenario.is_repeat_retirement_claim,
            retirementBenefitTaxTreatment: scenario.retirement_benefit_tax_treatment,
        });
    } catch (caught) {
        error = caught.constructor.name;
    }

    const entry = { name: scenario.name, error };

    if (result) {
        entry.result = {
            unpaid_salary_cents: stringOf(result.unpaidSalaryCents),
            prorated_thirteenth_month_cents: stringOf(result.proratedThirteenthMonthCents),
            monetized_leave_cents: stringOf(result.monetizedLeaveCents),
            monetized_leave_exempt_cents: stringOf(result.monetizedLeaveExemptCents),
            monetized_leave_taxable_cents: stringOf(result.monetizedLeaveTaxableCents),
            separation_pay_cents: stringOf(result.separationPayCents),
            taxable_separation_pay_cents: stringOf(result.taxableSeparationPayCents),
            total_annual_taxable_compensation_cents: stringOf(result.totalAnnualTaxableCompensationCents),
            total_annual_tax_due_cents: stringOf(result.totalAnnualTaxDueCents),
            annual_tax_adjustment_cents: stringOf(result.annualTaxAdjustmentCents),
            settled_tax_adjustment_cents: stringOf(result.settledTaxAdjustmentCents),
            tax_adjustment_cents: stringOf(result.taxAdjustmentCents),
            gross_final_pay_cents: stringOf(result.grossFinalPayCents),
            outstanding_loan_deductions_cents: stringOf(result.outstandingLoanDeductionsCents),
            final_withholding_tax_due_cents: stringOf(result.finalWithholdingTaxDueCents),
            total_final_deductions_cents: stringOf(result.totalFinalDeductionsCents),
            net_final_pay_cents: stringOf(result.netFinalPayCents),
            signed_net_final_pay_cents: stringOf(result.signedNetFinalPayCents),
            unfunded_deductions_cents: stringOf(result.unfundedDeductionsCents),
            is_separation_pay_tax_exempt: result.isSeparationPayTaxExempt,
            remarks: result.remarks,
        };
    }

    golden.final_pays.push(entry);
}

// The 13th-month cases cover the months of service of the calendar year, the
// actual earnings of the employee, and the tax-exempt ceiling of the
// release.
for (const hireDate of ['2019-05-01', '2026-01-01', '2026-06-15', '2026-12-31', '2027-01-01']) {
    for (const taxYear of [2025, 2026, 2027]) {
        golden.thirteenth_month.push({
            kind: 'months_worked',
            hire_date: hireDate,
            tax_year: taxYear,
            months_worked_in_year: engine.calculateMonthsWorkedInYear(hireDate, taxYear),
        });
    }
}

for (const monthlyRate of [0, 1500000, 3000000, 4500000, 12000000]) {
    for (const monthsWorked of [0, 1, 6, 12]) {
        for (const actualBasicEarned of [0, 3000000, 36000000, 108000000, 200000000]) {
            const result = engine.calculateEmployee13thMonth({
                employeeId: 'employee-1',
                employeeNumber: 'EMP-0001',
                fullName: 'Juan Dela Cruz',
                monthlyBasicRateCents: BigInt(monthlyRate),
                hireDate: '2020-01-01',
                monthsWorkedInYear: monthsWorked,
                unpaidAbsenceDays: 0,
                actualBasicEarnedCents: BigInt(actualBasicEarned),
                otherTaxableBonusesCents: 0n,
            });

            golden.thirteenth_month.push({
                kind: 'employee',
                monthly_basic_rate_cents: stringOf(monthlyRate),
                months_worked_in_year: monthsWorked,
                actual_basic_earned_cents: stringOf(actualBasicEarned),
                total_basic_earned_cents: stringOf(result.totalBasicEarnedCents),
                thirteenth_month_pay_cents: stringOf(result.thirteenthMonthPayCents),
                tax_exempt_portion_cents: stringOf(result.taxExemptPortionCents),
                taxable_excess_cents: stringOf(result.taxableExcessCents),
                is_prorated: result.isProrated,
                months_worked: result.monthsWorked,
            });
        }
    }
}

// The BIR 2316 worksheet cases cover the classification of the compensation
// of a regular employee and of a minimum wage earner.
const bir2316Cases = [
    {
        name: 'regular-employee',
        is_minimum_wage_earner: false,
        total_basic_salary_cents: 12_000_000,
        total_overtime_pay_cents: 500_000,
        total_holiday_pay_cents: 300_000,
        total_night_diff_pay_cents: 200_000,
        total_de_minimis_benefits_cents: 400_000,
        total_thirteenth_month_and_bonuses_cents: 1_000_000,
        total_other_taxable_allowances_cents: 150_000,
        total_sss_employee_share_cents: 1_800_000,
        total_philhealth_employee_share_cents: 350_000,
        total_pagibig_employee_share_cents: 300_000,
        total_tax_withheld_cents: 1_200_000,
    },
    {
        name: 'minimum-wage-earner',
        is_minimum_wage_earner: true,
        total_basic_salary_cents: 15_000_000,
        total_overtime_pay_cents: 100_000,
        total_holiday_pay_cents: 0,
        total_night_diff_pay_cents: 0,
        total_de_minimis_benefits_cents: 0,
        total_thirteenth_month_and_bonuses_cents: 0,
        total_other_taxable_allowances_cents: 0,
        total_sss_employee_share_cents: 2_250_000,
        total_philhealth_employee_share_cents: 375_000,
        total_pagibig_employee_share_cents: 300_000,
        total_tax_withheld_cents: 0,
    },
    {
        name: 'bonus-above-the-ceiling',
        is_minimum_wage_earner: false,
        total_basic_salary_cents: 30_000_000,
        total_overtime_pay_cents: 0,
        total_holiday_pay_cents: 0,
        total_night_diff_pay_cents: 0,
        total_de_minimis_benefits_cents: 0,
        total_thirteenth_month_and_bonuses_cents: 12_000_000,
        total_other_taxable_allowances_cents: 0,
        total_sss_employee_share_cents: 4_500_000,
        total_philhealth_employee_share_cents: 750_000,
        total_pagibig_employee_share_cents: 300_000,
        total_tax_withheld_cents: 500_000,
    },
    {
        name: 'no-earnings',
        is_minimum_wage_earner: false,
        total_basic_salary_cents: 0,
        total_overtime_pay_cents: 0,
        total_holiday_pay_cents: 0,
        total_night_diff_pay_cents: 0,
        total_de_minimis_benefits_cents: 0,
        total_thirteenth_month_and_bonuses_cents: 0,
        total_other_taxable_allowances_cents: 0,
        total_sss_employee_share_cents: 0,
        total_philhealth_employee_share_cents: 0,
        total_pagibig_employee_share_cents: 0,
        total_tax_withheld_cents: 0,
    },
    {
        name: 'contributions-cover-the-overtime',
        is_minimum_wage_earner: false,
        total_basic_salary_cents: 1_000_000,
        total_overtime_pay_cents: 500_000,
        total_holiday_pay_cents: 0,
        total_night_diff_pay_cents: 0,
        total_de_minimis_benefits_cents: 0,
        total_thirteenth_month_and_bonuses_cents: 0,
        total_other_taxable_allowances_cents: 0,
        total_sss_employee_share_cents: 1_200_000,
        total_philhealth_employee_share_cents: 0,
        total_pagibig_employee_share_cents: 0,
        total_tax_withheld_cents: 0,
    },
    {
        name: 'minimum-wage-earner-with-taxable-benefits',
        is_minimum_wage_earner: true,
        total_basic_salary_cents: 15_000_000,
        total_overtime_pay_cents: 0,
        total_holiday_pay_cents: 0,
        total_night_diff_pay_cents: 0,
        total_de_minimis_benefits_cents: 0,
        total_thirteenth_month_and_bonuses_cents: 0,
        total_other_taxable_allowances_cents: 100_000,
        total_sss_employee_share_cents: 2_250_000,
        total_philhealth_employee_share_cents: 375_000,
        total_pagibig_employee_share_cents: 300_000,
        total_tax_withheld_cents: 0,
    },
    {
        name: 'contributions-above-the-earnings',
        is_minimum_wage_earner: false,
        total_basic_salary_cents: 100_000,
        total_overtime_pay_cents: 0,
        total_holiday_pay_cents: 0,
        total_night_diff_pay_cents: 0,
        total_de_minimis_benefits_cents: 0,
        total_thirteenth_month_and_bonuses_cents: 0,
        total_other_taxable_allowances_cents: 0,
        total_sss_employee_share_cents: 1_000_000,
        total_philhealth_employee_share_cents: 0,
        total_pagibig_employee_share_cents: 0,
        total_tax_withheld_cents: 0,
    },
];

for (const testCase of bir2316Cases) {
    try {
        const result = engine.generateBir2316Certificate(
            2026,
            {
                employeeNumber: 'EMP-0001',
                firstName: 'Juan',
                lastName: 'Dela Cruz',
                middleName: 'Reyes',
                tin: '123-456-789-000',
                residentialAddress: '1 Main Street, Manila',
                isMinimumWageEarner: testCase.is_minimum_wage_earner,
            },
            {
                registeredName: 'Sweldoph Payroll Solutions, Inc.',
                tin: '123-456-789',
                rdoCode: '0102',
                registeredAddress: '2 Employer Street, Manila',
            },
            {
                totalBasicSalaryCents: BigInt(testCase.total_basic_salary_cents),
                totalOvertimePayCents: BigInt(testCase.total_overtime_pay_cents),
                totalHolidayPayCents: BigInt(testCase.total_holiday_pay_cents),
                totalNightDiffPayCents: BigInt(testCase.total_night_diff_pay_cents),
                totalDeMinimisBenefitsCents: BigInt(testCase.total_de_minimis_benefits_cents),
                totalThirteenthMonthAndBonusesCents: BigInt(testCase.total_thirteenth_month_and_bonuses_cents),
                totalOtherTaxableAllowancesCents: BigInt(testCase.total_other_taxable_allowances_cents),
                totalSssEmployeeShareCents: BigInt(testCase.total_sss_employee_share_cents),
                totalPhilhealthEmployeeShareCents: BigInt(testCase.total_philhealth_employee_share_cents),
                totalPagibigEmployeeShareCents: BigInt(testCase.total_pagibig_employee_share_cents),
                totalTaxWithheldCents: BigInt(testCase.total_tax_withheld_cents),
            },
        );

        golden.bir_2316.push({
            name: testCase.name,
            error: '',
            is_mwe: result.isMwe,
            total_basic_salary_cents: stringOf(testCase.total_basic_salary_cents),
            total_overtime_pay_cents: stringOf(testCase.total_overtime_pay_cents),
            total_holiday_pay_cents: stringOf(testCase.total_holiday_pay_cents),
            total_night_diff_pay_cents: stringOf(testCase.total_night_diff_pay_cents),
            total_de_minimis_benefits_cents: stringOf(testCase.total_de_minimis_benefits_cents),
            total_thirteenth_month_and_bonuses_cents: stringOf(testCase.total_thirteenth_month_and_bonuses_cents),
            total_other_taxable_allowances_cents: stringOf(testCase.total_other_taxable_allowances_cents),
            total_sss_employee_share_cents: stringOf(testCase.total_sss_employee_share_cents),
            total_philhealth_employee_share_cents: stringOf(testCase.total_philhealth_employee_share_cents),
            total_pagibig_employee_share_cents: stringOf(testCase.total_pagibig_employee_share_cents),
            total_tax_withheld_cents: stringOf(testCase.total_tax_withheld_cents),
            gross_compensation_income_cents: stringOf(result.partIVA.grossCompensationIncomeCents),
            total_non_taxable_compensation_cents: stringOf(result.partIVA.totalNonTaxableCompensationCents),
            total_taxable_compensation_cents: stringOf(result.partIVA.totalTaxableCompensationCents),
            tax_due_annual_cents: stringOf(result.partIVA.taxDueAnnualCents),
            tax_adjustment_cents: stringOf(result.partIVA.taxAdjustmentCents),
            refund_due_employee_cents: stringOf(result.partIVA.refundDueEmployeeCents),
            tax_payable_by_employee_cents: stringOf(result.partIVA.taxPayableByEmployeeCents),
            basic_mwe_cents: stringOf(result.partIVB.basicMweCents),
            holiday_pay_mwe_cents: stringOf(result.partIVB.holidayPayMweCents),
            overtime_pay_mwe_cents: stringOf(result.partIVB.overtimePayMweCents),
            night_diff_mwe_cents: stringOf(result.partIVB.nightDiffMweCents),
            thirteenth_month_exempt_cents: stringOf(result.partIVB.thirteenthMonthExemptCents),
            de_minimis_benefits_cents: stringOf(result.partIVB.deMinimisBenefitsCents),
            statutory_contributions_cents: stringOf(result.partIVB.statutoryContributionsCents),
            total_non_taxable_compensation_part_cents: stringOf(result.partIVB.totalNonTaxableCompensationCents),
            basic_salary_regular_cents: stringOf(result.partIVC.basicSalaryRegularCents),
            overtime_pay_taxable_cents: stringOf(result.partIVC.overtimePayTaxableCents),
            holiday_pay_taxable_cents: stringOf(result.partIVC.holidayPayTaxableCents),
            night_diff_taxable_cents: stringOf(result.partIVC.nightDiffTaxableCents),
            other_taxable_allowances_cents: stringOf(result.partIVC.otherTaxableAllowancesCents),
            thirteenth_month_excess_taxable_cents: stringOf(result.partIVC.thirteenthMonthExcessTaxableCents),
            total_taxable_compensation_part_cents: stringOf(result.partIVC.totalTaxableCompensationCents),
        });
    } catch (error) {
        golden.bir_2316.push({
            name: testCase.name,
            error: error instanceof RangeError ? 'RANGE_ERROR' : error.constructor.name,
            is_mwe: testCase.is_minimum_wage_earner,
            total_basic_salary_cents: stringOf(testCase.total_basic_salary_cents),
            total_overtime_pay_cents: stringOf(testCase.total_overtime_pay_cents),
            total_holiday_pay_cents: stringOf(testCase.total_holiday_pay_cents),
            total_night_diff_pay_cents: stringOf(testCase.total_night_diff_pay_cents),
            total_de_minimis_benefits_cents: stringOf(testCase.total_de_minimis_benefits_cents),
            total_thirteenth_month_and_bonuses_cents: stringOf(testCase.total_thirteenth_month_and_bonuses_cents),
            total_other_taxable_allowances_cents: stringOf(testCase.total_other_taxable_allowances_cents),
            total_sss_employee_share_cents: stringOf(testCase.total_sss_employee_share_cents),
            total_philhealth_employee_share_cents: stringOf(testCase.total_philhealth_employee_share_cents),
            total_pagibig_employee_share_cents: stringOf(testCase.total_pagibig_employee_share_cents),
            total_tax_withheld_cents: stringOf(testCase.total_tax_withheld_cents),
        });
    }
}

const alphalistInput = {
    taxYear: 2026,
    employer: {
        tin: '123-456-789',
        branchCode: '0000',
        registeredName: 'Sweldoph Payroll Solutions, Inc.',
        registeredAddress: '2 Employer Street, Manila',
        rdoCode: '0102',
    },
    schedule71: [
        {
            sequenceNumber: 1,
            employeeNumber: 'EMP-0001',
            tin: '123-456-789-000',
            branchCode: '0000',
            lastName: 'Dela Cruz',
            firstName: 'Juan',
            middleName: 'Reyes',
            region: 'NCR',
            employmentStatus: 'REGULAR',
            periodFrom: '2026-01-01',
            periodTo: '2026-12-31',
            grossCompensationCents: 3_600_000n,
            totalNonTaxableCents: 450_000n,
            statutoryContributionsCents: 450_000n,
            deMinimisCents: 150_000n,
            thirteenthMonthExemptCents: 300_000n,
            otherNonTaxableCents: 0n,
            totalTaxableCents: 3_150_000n,
            basicSalaryTaxableCents: 3_000_000n,
            thirteenthMonthTaxableCents: 0n,
            overtimeAndPremiumsTaxableCents: 150_000n,
            taxDueAnnualCents: 120_000n,
            taxWithheldPreviousEmployerCents: 0n,
            taxWithheldPresentEmployerCents: 120_000n,
            totalTaxWithheldCents: 120_000n,
            adjustmentCents: 0n,
            adjustmentType: 'ZERO',
            substitutedFiling: true,
        },
        {
            sequenceNumber: 2,
            employeeNumber: 'EMP-0002',
            tin: '987-654-321',
            branchCode: '0000',
            lastName: 'Santos, Jr.',
            firstName: 'Maria',
            middleName: '',
            region: 'NCR',
            employmentStatus: 'REGULAR',
            periodFrom: '2026-01-01',
            periodTo: '2026-12-31',
            grossCompensationCents: 1_200_000n,
            totalNonTaxableCents: 100_000n,
            statutoryContributionsCents: 100_000n,
            deMinimisCents: 0n,
            thirteenthMonthExemptCents: 0n,
            otherNonTaxableCents: 0n,
            totalTaxableCents: 1_100_000n,
            basicSalaryTaxableCents: 1_100_000n,
            thirteenthMonthTaxableCents: 0n,
            overtimeAndPremiumsTaxableCents: 0n,
            taxDueAnnualCents: 0n,
            taxWithheldPreviousEmployerCents: 50_000n,
            taxWithheldPresentEmployerCents: 0n,
            totalTaxWithheldCents: 50_000n,
            adjustmentCents: 50_000n,
            adjustmentType: 'PAYABLE',
            substitutedFiling: false,
        },
        {
            sequenceNumber: 3,
            employeeNumber: 'EMP-0003',
            tin: '',
            branchCode: '',
            lastName: 'Reyes',
            firstName: 'Ana',
            middleName: '',
            region: '',
            employmentStatus: '',
            periodFrom: '2026-01-01',
            periodTo: '2026-12-31',
            grossCompensationCents: 800_000n,
            totalNonTaxableCents: 0n,
            statutoryContributionsCents: 0n,
            deMinimisCents: 0n,
            thirteenthMonthExemptCents: 0n,
            otherNonTaxableCents: 0n,
            totalTaxableCents: 800_000n,
            basicSalaryTaxableCents: 800_000n,
            thirteenthMonthTaxableCents: 0n,
            overtimeAndPremiumsTaxableCents: 0n,
            taxDueAnnualCents: 0n,
            taxWithheldPreviousEmployerCents: 0n,
            taxWithheldPresentEmployerCents: 0n,
            totalTaxWithheldCents: 0n,
            adjustmentCents: 25_000n,
            adjustmentType: 'REFUND',
            substitutedFiling: false,
        },
    ],
    schedule72: [
        {
            sequenceNumber: 1,
            employeeNumber: 'EMP-0004',
            tin: '456-789-012',
            branchCode: '0000',
            lastName: 'Bautista',
            firstName: 'Jose',
            middleName: '',
            region: 'NCR',
            periodFrom: '2026-01-01',
            periodTo: '2026-12-31',
            dailyRateCents: 141_000n,
            grossCompensationCents: 500_000n,
            totalNonTaxableCents: 50_000n,
            basicMweCents: 480_000n,
            holidayPayMweCents: 0n,
            overtimePayMweCents: 20_000n,
            nightDiffMweCents: 0n,
            hazardPayMweCents: 0n,
            thirteenthMonthExemptCents: 40_000n,
            deMinimisCents: 10_000n,
            statutoryContributionsCents: 50_000n,
            otherNonTaxableCents: 0n,
            totalTaxableCents: 450_000n,
            taxDueAnnualCents: 0n,
            totalTaxWithheldCents: 0n,
            adjustmentCents: 0n,
            adjustmentType: 'ZERO',
        },
    ],
};

const alphalistSummary = engine.summarizeBir1604CAlphalist(alphalistInput);

golden.bir_1604c.push({
    name: 'alphalist',
    summary: {
        tax_year: alphalistSummary.taxYear,
        total_employees: alphalistSummary.totalEmployees,
        schedule_71_count: alphalistSummary.schedule71Count,
        schedule_72_count: alphalistSummary.schedule72Count,
        total_gross_compensation_cents: stringOf(alphalistSummary.totalGrossCompensationCents),
        total_non_taxable_cents: stringOf(alphalistSummary.totalNonTaxableCents),
        total_taxable_cents: stringOf(alphalistSummary.totalTaxableCents),
        total_tax_due_cents: stringOf(alphalistSummary.totalTaxDueCents),
        total_tax_withheld_cents: stringOf(alphalistSummary.totalTaxWithheldCents),
        total_refund_cents: stringOf(alphalistSummary.totalRefundCents),
        total_payable_cents: stringOf(alphalistSummary.totalPayableCents),
    },
    dat: engine.formatBir1604CAlphalistDat(alphalistInput),
    csv: engine.formatBir1604CAlphalistCsv(alphalistInput),
});

const doleReportInput = {
    taxYear: 2026,
    establishmentName: 'Sweldoph Payroll Solutions, Inc.',
    registeredAddress: '2 Employer Street, Manila',
    natureOfBusiness: 'Information Technology',
    contactPerson: 'Juan Dela Cruz',
    contactNumber: '+63 2 8123 4567',
    contactTitle: 'General Manager',
    batchResult: {
        taxYear: 2026,
        totalBenefitedEmployees: 2,
        totalThirteenthMonthPayCents: 750_000n,
        totalTaxExemptCents: 750_000n,
        totalTaxableExcessCents: 0n,
        employeeResults: [
            {
                employeeId: 'emp-1',
                employeeNumber: 'EMP-0001',
                fullName: 'Juan Dela Cruz',
                totalBasicEarnedCents: 3_600_000n,
                thirteenthMonthPayCents: 300_000n,
                taxExemptPortionCents: 300_000n,
                taxableExcessCents: 0n,
                isProrated: false,
                monthsWorked: 12,
            },
            {
                employeeId: 'emp-2',
                employeeNumber: 'EMP-0002',
                fullName: 'Maria Santos',
                totalBasicEarnedCents: 1_200_000n,
                thirteenthMonthPayCents: 100_000n,
                taxExemptPortionCents: 100_000n,
                taxableExcessCents: 0n,
                isProrated: true,
                monthsWorked: 6,
            },
        ],
    },
    excludedManagerialCount: 3,
};

golden.dole_report.push({
    name: 'annual-report',
    // The day of the report is the day the report is written, so the fixture
    // keeps the line out of the comparison.
    report: engine
        .formatDole13thMonthComplianceReport(doleReportInput)
        .replace(/Date: \d{4}-\d{2}-\d{2}/, 'Date: <today>'),
});

const target = join(__dirname, 'golden.json');

writeFileSync(target, `${JSON.stringify(golden, null, 2)}\n`);

console.log(`wrote ${target}`);
