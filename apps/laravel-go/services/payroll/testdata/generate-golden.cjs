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

const target = join(__dirname, 'golden.json');

writeFileSync(target, `${JSON.stringify(golden, null, 2)}\n`);

console.log(`wrote ${target}`);
