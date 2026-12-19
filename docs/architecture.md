# The architecture and the rules of the repository

The guide of the framework lives in [AGENTS.md](../AGENTS.md): it is the guide of the Laravel for Go starter kit, unchanged. This document holds the rules of **this** project.

## The rules

- Follow the official application structure: resource-oriented `handlers/`, `models/`, `actions/`, `jobs/`, `workflows/`, `events/`, `listeners/`, framework migrations, policies, and Inertia pages. Do not introduce custom repository/use-case layers or parallel framework conventions.
- Keep the shadcn starter's UI SDK components and theme as the frontend baseline. Add components through the shadcn CLI and review the generated files.
- Consult the exact documentation bundled with the installed `go.laravel.com` version before using a framework API. Never infer Laravel Go APIs from Laravel PHP.
- Money is centavos in an `int64`. No float ever touches an amount.

## The schema

The Laravel Go migrations own the schema of the domain. They are written idempotently (`create table if not exists`, `do $$ … exception when duplicate_object`), so they also apply to a database that already holds the tables of the legacy stack, and they build a whole database from nothing on a virgin one.

The Go baseline was verified column by column against the Prisma schema of the legacy stack — the column set, the types, the check constraints, the unique and index names, and the order of the labels of the PostgreSQL enums. `tests/feature/schema_test.go` keeps the whole domain honest.

## The second factor of an account

Every account manages its own multi-factor authentication on the security page (`handlers/mfa/enrollment.go`). It is the account holder's own: no one administers another account's second factor here.

- Starting the setup stores a secret; it never turns the second factor on. The page shows the secret and its QR until the first code confirms it, so the page can be reloaded without losing the setup.
- The first valid code turns the second factor on and generates ten backup codes. The codes are shown once and stored only as hashes.
- Regenerating the backup codes and turning the second factor off both require the password, so a stolen session alone cannot lock the account holder out or remove the second factor. Turning it off also requires a valid code.
- The secret ends at NULL when the second factor is turned off, and the row is written directly, because the column is cleared rather than merely changed.
- Every change of the second factor writes an audit entry.

## The accounts of the organization

The HR administers the portal accounts on the accounts page (`handlers/users`, `services/users.go`). This is the highest privilege in the organization: an account holds a role, which decides what it can reach, and a link to an employee record, which decides whose leave, payslips, and loans it acts for.

- Only the HR and the super administrators hold the privilege, and only a super administrator may create or touch the super administrator role.
- An account cannot change its own access, so a person cannot lock themselves out or promote themselves by accident.
- Changing the access ends the sessions of the account: a demoted or deactivated account must not keep working on a session it already holds.
- The password is hashed before it is stored and the email is unique, whatever the casing.
- One employee record belongs to one account, so the link is guarded against a second account claiming the same employee.
- Every change writes an audit entry.

The account holder sees who they are on the profile page (`handlers/profile`): the account and the employee record it acts for, with the way to their own payslips, loans, leave, and attendance. The profile only reads the link; the HR makes it, and never the account holder for themselves.

## The payroll engine

`packages/payroll-engine` was the oracle of the Go port: it had run every payroll the employer ever paid. It is gone now, and `services/payroll` is the engine.

The proof of the port is the golden fixture at `services/payroll/testdata/golden.json`: the legacy TypeScript engine produced it over a wide range of inputs, and the Go tests compare every amount with it. A change to the engine must keep every amount equal.

- The 13th-month release (`services.ExecuteThirteenthMonth`) prices itself on the basic pay the employees really earned: only the payslips of the disbursed regular cutoffs count, and their absences are not subtracted twice. A later release of the same year is a true-up that pays only what is still due.
- The year-end tax review (`services.YearEndReviewQueue`) is a read-only queue: a blocked row never carries a figure, and a computed tax difference is never a payment.

## The compliance evidence ledger

The tax evidence is written once and never changed: the prior-employer declarations, the documents of the previous employers, the monthly remittance references, the year-end settlements, and the BIR 2316 certificates. A correction is a **proposal** that waits for a second, authenticated reviewer; the rows it replaces stay in the history.

- The four-eyes rule holds: the person who asks for a correction never reviews it, and the reviewer must be an active HR or admin of the organization.
- The source fingerprint (`services/sourcefingerprint.go`) is a SHA-256 over a canonical, key-sorted projection of the sources. A proposal whose sources changed in the meantime is refused, never published on stale figures.
- A computed difference is never a payment: the settlement always recomputes the amount from the disbursed ledger.
- The amounts of the evidence are the assertions of the employer. They are never independently verified, and never a proof of a filing.

## The source documents of the evidence

The scan or the photograph behind a reference string is stored by `services/compliancedocuments.go` and `handlers/compliance/documents.go`. Storing it does not verify it.

- A document supports one evidence record — a declaration, a document of a previous employer, a remittance, a settlement, or a correction. It never stands alone: the target must exist in the organization.
- Only a PDF, a JPEG, and a PNG are accepted, and the type is read from the bytes of the file, never from the name the uploader typed. The document holds at most 10 MiB.
- The file is written to the documents disk under `organizations/{org}/compliance/{id}/{name}`, and the row keeps its SHA-256, so a reviewer can tell whether the stored bytes are the bytes that were uploaded.
- The file is stored first and the row and the audit entry commit together; when the row cannot be written, the file is removed again, so no row points at a missing file and no orphan outlives a failed request.
- Only the HR stores a document; anyone who may read the compliance evidence may download it. A document of another organization is hidden exactly as the evidence it supports is hidden.
- A stored document is still an assertion of the employer. It is never a verified source until a reviewer checks it against the document it claims to be.

## The bank transmittal

The file a bank reads to pay the employees of a run is built by `services/banktransmittal.go`. It holds only the accounts of the bank, and never a missing or a placeholder account number: an instruction that names no account is not a payment.

- The layouts of the employer are the ones of BDO Auto-Credit, BPI ExpressLink and BizLink, The Portal Corporate of UnionBank, and Metrobank Direct Corporate Banking. **They are not verified bank specifications**: they must be confirmed with the bank before a live payment.
- The amounts are written from the integer centavos, so no cent is lost to a float.
- A field that a bank would read as a formula is refused, never written.

## The employee records

The employee and the compensation profile are written together (`services/employees.go`): a rate that was never written never pays.

- The three rates of a profile are derived from the rate the form carries and the divisor of the work schedule: the monthly rate of a daily employee is the daily rate times the divisor over twelve, and the hourly rate is the daily rate over eight.
- The rates are only recomputed when the form carries them, so a change of the department never rewrites the pay of the employee.
- The email of an employee is unique in the organization, and the branch, the department, and the work schedule must belong to it.
- The number of an employee is written once: the numbers of the employees who left stay unchanged.
- An employee is deleted only when they have no login account and no payroll records: the account is deactivated first, and the payroll records are the history of the pay, so the employee is terminated instead. The employee's other records — the compensation, the allowances, the loans, the leave, the attendance, and the tax evidence — fall with them, as the schema cascades them.

## The holiday calendar and the working patterns

The holiday calendar and the working patterns are written (`services/holidays.go`, `services/workschedules.go`).

- A holiday carries the kind of day the payroll understands: a regular holiday, a special non-working day, a special working day, or a double holiday. The date of a holiday is never changed: a holiday that moved is another holiday.
- The organization never holds two holidays on the same date.
- The national holidays of a year are computed: the Easter feasts come from the anonymous Gregorian algorithm, and the National Heroes Day is the last Monday of August. The dates the organization already configured are left alone, so the calendar is never written twice.
- The working patterns are written with the days and the hours they hold, and the divisor is one of the three the payroll accepts: 261 for a five-day week, 313 for a six-day week, and 365 for a continuous operation. The break of a shift is always shorter than the shift.
- The organization never holds two default working patterns: the demotion of the old default and the promotion of the new one happen in the same transaction.
- A working pattern the employees still follow is never removed, and the employees of another organization never join a schedule of this one.

## The loans

The loans are written (`services/loans.go`).

- The balance of a new loan is its total amount: a loan that was never paid carries the whole amount.
- A payment and the balance of the loan commit together, and the balance is written with a condition: two payments of the same balance cannot both lower it.
- A payment never lowers the balance below zero, and the loan is closed when the balance reaches zero.
- A closed loan is not a paid loan: the balance it carries stays the balance it had.
- The loans of the employees of another organization stay hidden, and the payments of the payroll are written with the amount in centavos: no amount is ever a float.
- The list can be filtered by status (open, closed, or all), by loan type, by employee, and by a case-insensitive search over the employee and the reference. The summary stays the aggregate of the whole organization: the filter narrows the list, never the figures above it.

## The attendance

The attendance is written (`services/attendancewrites.go`), and the biometric device is read by the Go engine (`services/payroll/biometrics.go`).

- The attendance of a date that a payroll run already consumed is never written: a run that was disbursed cannot be changed by an attendance that arrives later. A cancelled run never consumed the attendance.
- A correction names the record that was read: a record that changed in the meantime is never overwritten, and the double holidays and the premium breakdowns the form cannot replace are never touched.
- An absent day carries no punch and no minute, and the overtime and the night differential never exceed the worked minutes.
- The biometric engine reads the clock of the device: the values without an offset are the wall time of the Philippines, and the values with an offset are instants. The civil date of a punch is always the Manila date.
- The import is never an approval: the hours of a shift, the break, the classification of a holiday, and the anomalies of the punches are for the HR to review. The import covers the whole organization, so the department managers are refused.
- A malformed row stops the import: an attendance that was never read is never silently dropped.

## The leave credits

The leave credits are allocated (`services/leavecredits.go`).

- The operation names the allocation: the same name never allocates twice, and the same name with another payload is refused.
- The balance is written with its revision, so two allocations of the same balance never both write.
- The credits of a year are whole or half days, and the total is never below the credits the employee already used.
- A new leave type is a policy code in uppercase, and a type that already exists with another casing is never created a second time.
- The allocation never assumes that the employee used nothing: approved paid leave without a recorded balance stops the allocation.
- The HR never allocates the credits of their own record.
- The table of the attestations is append-only: it is the attestations of the credits, not the balance itself.

## The leave policies

The leave policies are written (`services/leavepolicies.go`).

- The leave type is a code in uppercase, and the organization has one policy per leave type.
- The credits of the year are whole or half days, the eligibility runs from 0 to 120 months, and a capped carryover needs a positive maximum.
- A policy that is not capped carries no maximum: the cap is cleared when the policy changes.
- Removing a policy leaves the balances of the employees alone: they are the credits they earned, not the rule that granted them.
- The accrual names the period (`ACCRUAL-<year>-<period>-<type>`): the same accrual never runs twice for the same employee.
- The accrual respects the eligibility of the policy: an employee who has not served the months the policy asks for is skipped, not granted.
- The preview of the accrual and of the carryover writes nothing.
- The carryover goes to the year that follows the year it comes from, and it names the years: it never runs twice.
- The accrual and the carryover write the balance and their attestation together, one employee at a time.

## The withdrawal of a leave request

The withdrawal and the reversal are written (`services/leavecancellation.go`).

- The employee withdraws their own pending request; the staff may withdraw any pending request.
- The reversal of an approval belongs to the HR, and never to the employee whose leave it was.
- A cancellation needs a reason of 10 to 500 characters.
- A pending withdrawal never reverses an approval: the status the caller read is the status the cancellation expects.
- The reversal refuses the leave days that a payroll run that was not cancelled already covered: the cancellation never rewrites a payslip.
- The reversal gives the credits back only when the debit can be traced back to the balance it came from; a missing or inconsistent balance is reconciled by hand.
- The balance is restored with its revision: a balance that changed in the meantime is never rewritten.
- The replay of a cancellation returns the request unchanged: the credits are never given back twice.
- The preview of the cash monetization of the unused leave never invents an entitlement: the credits must be recorded before they are converted, and the preview is a computation, not a payment.

## The cutoff of the month

The cutoff of the month and its readiness score are read (`services/cutoffscheduler.go`).

- The first cutoff covers the first fifteen days of the month, and the second cutoff covers the rest of it.
- The calendar is the civil calendar of the Philippines: the reference date is read eight hours ahead of UTC.
- The payment day is the 20th for the first cutoff and the 5th of the next month for the second cutoff.
- The score says what is missing: an unrun payroll, an unapproved attendance, a leave request that waits for a decision. It is a readiness score, not a statement that the payroll is correct.
- The cutoff only reads: it never touches the balances, the attendance, or the leave.

## The final pay

The final pay of an employee is previewed (`services/finalpay.go`).

- The preview posts nothing: no leave is debited, no debt is collected, no payroll is written, and no payment is made.
- The scenario is explicit: the separation type, the exit date, the unpaid days, the monetized leave, the authorized loan deduction, and the retirement inputs.
- The exit date cannot precede the recorded hire date or the date of birth, and the year of the exit must be between 2023 and 2100.
- The final pay needs the disbursed payslips of the exit year, and it refuses the pay of a payroll that was not disbursed.
- The daily rate of a monthly employee follows the divisor of the work schedule of the employee: the stored rate can predate a schedule change.
- The monetization of the leave needs the recorded balance and the history of the year, including a verified zero. No entitlement is assumed.
- The authorized loan deduction cannot exceed the recorded debt, and it needs the reference of the authorization that allows it.
- A retirement needs the reviewed tax treatment of the benefit, the history of the retirement claims, and the reference of the reviewed source. An exemption cannot assume that this is the first claim.
- A service-year override cannot establish the five-year statutory retirement minimum.
- The preview of the final pay of a minimum wage earner is refused: the exempt wage components need a manual tax review.

## The document of a payslip

The document of a payslip is rendered (`services/payslippdf.go`).

- The document shows the earnings and the deductions of the cutoff, the net pay, and the employer contributions for reference.
- The document is a statement of the payroll run, not a proof that the money was paid.
- The document opens with the date of birth of the employee, as the payslips of the former application did. The protection keeps the document from being read by accident; it is not a guarantee that the document reaches only the employee.
- The document is written to the documents disk, and the payslip keeps the path where it was stored.
- The employee downloads the payslips of their own released runs: a run that is not approved and not disbursed is not theirs yet.
- The staff download the payslips of the organization; a department manager only downloads the payslips of the department they manage.
- A payslip of another organization is never found.
- The same document can be sent to the employee by email (`services/payslipemail.go`, `mails/payslip.go`): the protected PDF is the attachment, and the body names the employer, the cutoff, and how the document opens — the pay is never repeated in the body. Queuing is not delivery: the email goes to the mail queue, and the `MAIL_MAILER` setting (the `log` mailer by default) decides whether it is logged or sent. An employee without an email address stops the run, so a payslip with nowhere to go is a fact the employer sees.

## The document of the year-end tax worksheet

The worksheet of an employee is drawn as a document (`services/bir2316pdf.go`).

- The document is an internal reconciliation worksheet. It is not a BIR Form 2316, it is not a certificate of tax withheld, and it is not a proof that any tax was remitted.
- The figures come from the payslips that were disbursed and from the evidence that was recorded. A source reference is an attestation, not a verified document.
- The worksheet is only drawn when the year reconciles: a missing classification, an unclassified benefit, or a difference against the recorded payslips stops the document.
- The document is written to the documents disk.
- The staff download the worksheet; the employees never do.
- An employee of another organization is never found.

## The transactions of the domain

The legacy stack ran its leave, payroll, and compliance work at the serializable or the repeatable-read level. `services/transactions.go` keeps that: the helper raises the level of the transaction it begins with its first statement.

A caller that already holds a transaction keeps the level of that transaction, because PostgreSQL refuses a level change inside a savepoint. The test harness wraps every test in such a transaction.

A conflict of the database is retried three times, the way the legacy stack retried its payroll transactions. The work inside a transaction must therefore be free of side effects that cannot safely repeat.

## The writes of the framework

- `model.Update` writes only the values that differ from the model it holds. The values travel in the `db.Values` of the call, and the model must still hold the old value when the call is made: a value the model already holds is never written. The framework reads the row back into the model after the write. Use `db.Table(...).Update(...)` when the write must happen whatever the model holds.
- A write that filters on a joined table needs a subquery: `db.Table("LoanPayment").WhereIn("payslipId", db.Table("Payslip").Select("id").Where(...))`. The framework refuses an update or a delete that carries a join.
- The Go 1.27 compiler hides a package-level declaration named `Manila`, and every later name that starts with it, from the packages that import it. The time zone of the Philippines is therefore `services.Philippine`, and its helpers are `PhilippineToday`, `PhilippineDate`, and `PhilippineYear`.

## The local services

There is no Docker in this project. The services run natively:

- **PostgreSQL** — the database. `scripts/start-local-db.ps1` starts the PostgreSQL of WSL and waits for it; `scripts/configure-wsl-postgres.sh` configures it the first time.
- **Redis** — the cache and the queues. The queue lives in its own Redis database, so clearing the cache never erases pending jobs.

## The verification

```bash
gofmt -w .
go test ./...
go vet ./...
npm run types:check
npm run check
npm run build
```

The CI runs the same checks, and it applies every migration to a virgin database to prove that the schema builds from nothing.
