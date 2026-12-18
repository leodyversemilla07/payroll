# Payroll workflow

How money moves from setup to payslips in this system. All paths below are
enforced in code, not convention — see the referenced sources.

## What the application does today

The Laravel for Go application implements the money path of the workflow: the
attendance of a cutoff, the calculation of the payslips, the lifecycle of the
run, the 13th-month release, the leave workflow, and the compliance worksheets
(the year-end review, the monthly withholding summary, the BIR 1604-C alphalist,
and the DOLE 13th-month report).

The stages that still wait for their port are marked **pending** below: the
cutoff scheduler, the bank transmittal, the payslip PDFs, the stored source
documents of the compliance evidence, and the writes of the employees, the
work schedules, the holidays, the loans, and the attendance.

## Run lifecycle

```mermaid
stateDiagram-v2
    [*] --> PROCESSING: trigger run
    PROCESSING --> AUDITED: calculation commits
    PROCESSING --> [*]: validation fails
    AUDITED --> APPROVED: checker approves (maker ≠ checker)
    AUDITED --> CANCELLED: cancel (newest-first)
    APPROVED --> DISBURSED: disburse (point of no return)
    APPROVED --> CANCELLED: cancel (newest-first)
    DISBURSED --> [*]: payslips live
    CANCELLED --> [*]: postings reversed, cutoff re-runnable
    note right of DISBURSED
        Disbursed runs cannot be cancelled.
        Cancel first, then re-run.
    end note
```

Transitions: `APPROVE` only from `AUDITED`, `DISBURSE` only from `APPROVED`,
`CANCEL` from `DRAFT`/`PROCESSING`/`AUDITED`/`APPROVED`
(`services/payrollruns.go:254`, `services/payrollruns.go:323`,
`services/payrollruns.go:393`).
Conditional writes make concurrent transitions conflict instead of
double-applying: the status is written with a `WHERE` clause that names the
status it replaces, and the affected-row count must be one.

## End-to-end flow

```mermaid
flowchart TD
    subgraph Setup["0 · Foundation (one-time)"]
        ORG[Organization + IDs<br/>TIN · SSS · PHIC · HDMF · RDO]
        EMP[Employees + compensation<br/>rates · allowances · statutory IDs]
        POL[Leave policies + credits<br/>Holiday calendar<br/>Users + roles]
    end

    subgraph Inputs["1 · Continuous inputs"]
        DTR[DTR punches<br/>import · entry · corrections]
        LEAVE[Leave file → approve<br/>credits auto-debited]
        LOAN[Loan enrollment<br/>amortization schedule]
    end

    subgraph Cutoff["2 · Cutoff cadence"]
        SCHED[Scheduler: 1–15 pay 20th<br/>16–end pay 5th next month<br/>readiness % + alerts]
    end

    subgraph Trigger["3 · Trigger run (maker)"]
        GUARD[Dup guards · ordering<br/>standard-cutoff + comp checks<br/>serializable txn, idempotent]
    end

    subgraph Calc["4 · Per-employee calculation"]
        ATT[Attendance + paid-leave overlay<br/>missing dates block]
        ALLOW[Allowances · monthly split]
        LOANDED[Loan window check + deduct<br/>balances + ledger posted]
        TAX[1st-cutoff actuals → 2nd-cutoff base<br/>SSS/PHIC/HDMF on 1st · tax on 2nd<br/>₱90k de minimis bucket]
    end

    subgraph Release["5 · Checker + release"]
        AUDITEDR[AUDITED]
        APPROVE{Approve?<br/>maker ≠ checker}
        DISB{Disburse?}
        CANCEL{Cancel?<br/>newest-first}
    end

    subgraph Outputs["6 · Outputs"]
        PDF[Payslip PDFs + run ZIP<br/>Notifications]
        BANK[Bank transmittal + BIR 1601-C<br/>evidence exports]
    end

    subgraph YearEnd["7 · Year-end + compliance"]
        REM[Monthly remittance evidence]
        REC[Reconciliation → settlement]
        BIR2316[BIR 2316 issue/void + PDFs<br/>1604-C · DOLE 13th-month]
        THIRTEEN[13th-month special runs<br/>true-ups, PD 851]
    end

    Setup --> Inputs --> Cutoff --> Trigger --> Calc
    Calc --> AUDITEDR --> APPROVE
    APPROVE -- yes --> DISB
    APPROVE -- no --> CANCEL
    DISB -- yes --> Outputs
    DISB -- no --> CANCEL
    CANCEL -- reversed --> Trigger
    Outputs --> YearEnd
```

## Stage details

### 0 · Foundation
Organization record, branches, departments, employees with compensation
profiles, allowances, leave policies/credits, holiday calendar, and role
assignments. Human operators are linked employee records; only the bootstrap
system account stays unlinked.

The organization, the branches, the departments, and the leave balances are
**read-only** today (`handlers/leaves`); the writes wait for their port. The
employees are written: the registration and the change of an employee carry
the compensation profile (`services/employees.go`). The final pay of an
employee is previewed, never posted (`services/finalpay.go`). The holiday
calendar and the working patterns are written too (`services/holidays.go`,
`services/workschedules.go`).

### 1 · Continuous inputs
- **DTR**: biometric CSV import with anomaly detection, manual entry, and
  audited corrections. Missing dates are never invented — every weekday needs
  an explicit approved record (`services/attendance.go:152`,
  `services/payroll/attendance.go:74`). The punches, the corrections, and the
  import are implemented (`services/attendancewrites.go`,
  `services/payroll/biometrics.go`).
- **Leaves**: file → department-scoped approve/reject → credits debited
  (`services/leaves.go:63`, `services/leaves.go:136`); the allocation of the
  credits is implemented (`services/leavecredits.go`); the policies, the
  accrual, and the carryover are implemented
  (`services/leavepolicies.go`); the withdrawal of a request, the reversal of
  an approval, and the preview of the SIL conversion are implemented
  (`services/leavecancellation.go`).
- **Loans**: enrollment with amortization terms; balances never negative. The
  amortization of a run and the enrollment, the payments, and the closing of
  a loan are implemented (`services/loans.go`).

### 2 · Cutoff cadence
Semi-monthly periods derived in Asia/Manila civil time
(`services/payrollruns.go` reads the period of the request; the automatic
scheduler and its readiness score are **pending**).

### 3 · Trigger (maker)
`services.ExecuteRun` (`services/payrollruns.go:106`): duplicate-month guards,
first/second ordering rules, full-standard-cutoff shape for monthly pay,
compensation-profile presence — all inside a serializable transaction with
retry and an idempotency key, so replays return the existing run.

### 4 · Calculation
Per active employee: approved attendance with paid-leave overlay, allowance
resolution, loan eligibility and posting, second-cutoff tax base read from
actual first-cutoff payslips, YTD ₱90,000 de minimis bucket, then
`CalculatePhilippinePayroll` (`services/payroll/calculation.go:168`:
SSS/PhilHealth/Pag-IBIG on 1st cutoff, withholding tax on 2nd). Any
unresolvable state aborts that employee with a named error — never a guessed
number.

### 5 · Checker and release
Approve (different user enforced), disburse (irreversible), or cancel with
full reversal of loans, payments, payslips, and the run row. Every transition
is audit-logged and notifies the right audience (approvers, payroll staff,
all users on disbursement).

### 6 · Outputs
Payslip PDFs, run ZIP and self-service payslips — **pending**. The bank
transmittal of a run is implemented (`services/banktransmittal.go`), and the
monthly withholding summary is the working copy of the BIR 1601 return today
(`services/withholding.go`).

### 7 · Year-end and compliance
Versioned monthly remittance evidence, reconciliation preview, settlement
recording, BIR 2316 issuance/voiding with PDFs, 1604-C alphalist, DOLE
13th-month report, 13th-month true-up runs, and reviewed tax corrections.

Today: the year-end review queue (`services/yearendtax.go:184`), the 13th-month
release (`services/thirteenthmonth.go:69`), the BIR 1604-C alphalist
(`services/alphalist.go`), and the DOLE 13th-month report
(`services/dolereport.go`).

The evidence write ledger is implemented (`services/evidence.go`,
`services/corrections.go`): the prior-employer declarations, the documents of
the previous employers, the monthly remittance references, the settlements,
and the BIR 2316 issuance and voiding, with the four-eyes correction review.
The compliance documents themselves (the stored source files) are pending.

## Invariants (hold at every stage)

- Tenant isolation on every query (`organizationId` scoping); a record of
  another organization is hidden as a 404, never as a 403.
- Role enforcement in API and UI for all five roles.
- No silent money movement: no invented attendance, no estimated tax base,
  no over-collection, no self-approval, no post-disbursement edits.
