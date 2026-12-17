# Payroll — Laravel for Go application

This is the canonical application of the payroll platform: a standard [Laravel for Go](https://laravel.com/go/docs) application with an Inertia v3 + React 19 frontend, built from the official [`shadcn/laravel-starter-kits`](https://github.com/shadcn-laravel-starter-kits) `go-react` starter.

It replaces the legacy Next.js + NestJS + tRPC + Prisma stack, which stays operational until every domain has moved over.

## Requirements

- Go 1.27+
- Node 24+
- PostgreSQL 16+ (the legacy stack's `docker-compose.yml` and `scripts/start-local-db.ps1` both work)

## Getting started

```bash
cp .env.example .env
# set DATABASE_URL, then:
go run . key:generate
go run . migrate
go run . db:seed
pnpm install
pnpm build          # or: pnpm dev, for the Vite dev server
go run . serve --host 127.0.0.1 --port 8000
```

The portal is then at <http://127.0.0.1:8000>.

## How it fits the migration

The domain schema is still owned by the legacy Prisma stack, so both applications read and write the same tables:

- `models/` maps the existing `"User"`, `"Organization"`, `"MfaTicket"`, and domain tables, keeping their original column names (`db:"passwordHash"`, `db:"organizationId"`, …).
- The migrations in `database/migrations/` create the framework's own tables (sessions, cache, jobs) and the whole domain baseline. The domain statements are written to be idempotent, so they do nothing on a database Prisma already migrated and build the schema on a fresh or test database.
- When the schema changes hands, the domain statements are replaced with the schema builder's own definitions.

## What the application does today

| Area | Where |
| --- | --- |
| Sign-in, MFA, password reset, account lock | `handlers/sessions`, `handlers/mfa`, `handlers/passwords` |
| Employees, their records, and their leave | `handlers/employees`, `handlers/leaves` |
| The holiday calendar and the working patterns | `handlers/holidays` |
| The payroll runs and the payslips | `handlers/payroll` |
| The year-end tax review and the reconciliation worksheets | `handlers/compliance`, `services/yearendtax.go` |
| The attendance of the employees | `handlers/timekeeping`, `services/attendance.go` |
| The notifications of the signed-in user | `handlers/notifications` |
| The statutory contributions, the withholding tax, the payslip arithmetic, the leave monetization, and the final pay | `services/payroll` |

Every amount is a Philippine centavo held in an `int64`. No float ever touches money.

### The leave workflow

The employees file their leave, and the approvers decide it:

- `services.FileLeaveRequest` checks the request against the working pattern of the employee: the days must match the working days of the range, unless the request is a half day, and the request may not overlap a request that is already pending or approved.
- `services.DecideLeaveRequest` approves or rejects the request inside one transaction: the decision, the debit of the leave credit, and the revision of the credit are committed together. The debit only happens when the credit still holds the days of the request, so two decisions that race cannot both take the same days.
- The approval is refused when a payroll run already covered the days, because an approval never rewrites a payslip that was already paid.
- The approver may not decide their own request, and a request of another organization is hidden.
- Every decision writes an audit entry, with the passwords, the secrets, the bank details, and the government numbers of an employee redacted.

The helpers of `services/transactions.go` raise the isolation level of the transaction they begin, the way the legacy stack ran its leave, payroll, and compliance work at the serializable level. A caller that already holds a transaction — the test harness wraps every test in one — keeps the level of that transaction, because PostgreSQL refuses a level change inside a savepoint.

### The attendance of a cutoff

The payroll is calculated from the attendance of the employees, never from a guess:

- `services.CutoffAttendance` reads the attendance of every working day of the cutoff and summarizes it for the engine. The attendance must be complete and approved: a missing day is never invented as attendance or as absence.
- A full paid-leave day replaces the attendance of that date. It is not worked time, but it must not create an unpaid absence either. A paid leave that contradicts the worked time of the day is refused.
- A half-day leave keeps the attendance of its date and earns a half-day credit on top. The deductions of the day are reconciled with that credit, so the shortfall of the half shift is never charged twice.
- `services.UnpaidAbsenceDays` counts the absences of a calendar year on the working days only, because only those absences reduce the base of the thirteenth month.

### The payroll runs

The payroll staff calculates a run, and another payroll staff member approves it:

- `services.ExecuteRun` calculates the payroll of a cutoff and writes the payslips of every active employee, the amortization of their loans, the audit entry, and the notifications in one transaction. A replay of the same cutoff returns the run that already exists, so a request that timed out never pays a cutoff twice. A replay with another payment date, a second run of the same month, and a cutoff that arrives out of order are refused.
- `services.ApproveRun` moves an audited run to the approved status. The approver must differ from the user who processed the run: the run is checked by someone else.
- `services.DisburseRun` moves an approved run to the disbursed status. It is the point of no return for a cancellation.
- `services.CancelRun` removes the run and its payslips and credits the amortization of the loans back. A disbursed run, a later run that builds on it, and a bank transmittal batch that references it block the cancellation. The audit log keeps the whole trail.

### The 13th-month release

The employer releases the 13th-month pay of a calendar year with `services.ExecuteThirteenthMonth`:

- The release pays a twelfth of the basic pay every employee really earned in the year. Only the payslips of the regular cutoffs that were disbursed count, and their absences are not subtracted twice, so a rate change or a partial year is priced on the pay the employee really received.
- The PHP 90,000 annual bucket of the TRAIN law prices the release: the part that fits under the ceiling is tax-exempt, the overflow is taxable compensation, and the monthly withholding table takes the tax of the overflow. The de minimis excess and the bonuses of the year are counted against the bucket.
- A release that follows another one of the same year is a true-up: it pays only what is still due, and the prior release must have been disbursed first. A release that repeats a cutoff never pays twice, and a cutoff with another payment date is refused.
- The release carries no basic pay, no statutory contribution, and no loan amortization: a bonus is not subject to SSS, PhilHealth, or Pag-IBIG.

### The year-end tax review

The payroll staff reads the reconciliation of a tax year, and the worksheet of every employee of it:

- `services.YearEndReviewQueue` builds the read-only review queue of a year: the employees with a payslip that was paid in the year, and the state of the reconciliation of each of them. A blocked row never carries a figure: a missing evidence is never read as a zero-tax employee.
- `services.YearEndEmployeeWorksheet` computes the worksheet of one employee. The worksheet is an internal projection and not a BIR Form 2316: it must never be signed, filed, or sent to an employee as the form.
- The monthly remittance evidence must agree with the payslips of the year. A month without evidence, a month whose evidence differs from the payslips, and a remittance of a month without a payroll are all reported and block the rows of the year.
- The prior-employer declaration of the employee is part of the year. Without it, the row waits for a review.
- The income of the previous employers joins the figures of the present employer in one graduated-table computation (RR 11-2018 §2.79). The prior taxable income is taken as stated: the previous employer applied its own PHP 90,000 cap, and it is never re-bucketed.
- A computed difference is never a payment. A recorded settlement only covers what it really covered, so the remaining balance is derived live.

The computation of the worksheet lives in `services/payroll/bir2316.go` and the golden fixture proves it against the TypeScript oracle.

### The payroll engine

`packages/payroll-engine` of the legacy stack has run every payroll the employer ever paid, so it is the oracle of the Go port. A generator runs the TypeScript engine over the boundaries of every table and writes the results into `services/payroll/testdata/golden.json`; the Go tests read that fixture and compare every amount. The tests fail the moment the two engines disagree by a single centavo.

Regenerate the fixture after a change to either engine:

```bash
pnpm --filter @workspace/payroll-engine build
node services/payroll/testdata/generate-golden.cjs
go test ./services/payroll/...
```

## The infrastructure

The application reads its infrastructure from the environment, the way the framework expects:

| Part | Where it lives | Setting |
| --- | --- | --- |
| The database | PostgreSQL | `DATABASE_URL` |
| The sessions | The database | `SESSION_DRIVER=database` |
| The cache | Redis, in the database `REDIS_CACHE_DB` | `CACHE_STORE=redis` |
| The queues | Redis, in the database `REDIS_QUEUES_DB` | `QUEUE_CONNECTION=redis`, `REDIS_QUEUE_CONNECTION=queues` |
| The documents | The object storage of the deployment, or the local disk | `AWS_*`, `FILESYSTEM_DISK` |
| The email | The `log` mailer, or Resend | `MAIL_MAILER`, `RESEND_API_KEY` |
| The traces | OpenTelemetry, over OTLP | `OTEL_*` |

The queues keep a Redis database of their own, so clearing the cache never erases the jobs that wait for a worker. The queues of the application are `default`, `documents`, `mail`, `exports`, and `scheduled`; a worker drains them in that order with `go run . queue:work --queue=documents,mail,exports,scheduled,default`.

## Authentication

The portal signs users in against the shared account table:

- The password hashes the legacy stack wrote (scrypt) verify, and a successful sign-in replaces them with the framework's bcrypt hash. The legacy stack verifies both formats, so an account keeps working in either application.
- Accounts lock for 15 minutes after five wrong passwords, and deactivated accounts can neither sign in nor keep a session.
- Accounts with a second factor are sent through a single-use MFA ticket: a TOTP code from the authenticator app, or one of the hashed backup codes.

## Commands

| Command | What it does |
| --- | --- |
| `go run . serve` | Runs the application |
| `go run . migrate` | Runs the migrations |
| `go run . db:seed` | Seeds an organization and an administrator |
| `go run . route:list` | Lists the routes |
| `go run . queue:work` | Runs the queue worker |
| `go test ./...` | Runs the tests |
| `pnpm types:check` | Typechecks the frontend |
| `pnpm check` / `pnpm check:fix` | Lints and formats the frontend |
| `pnpm build` | Builds the frontend assets |

See `AGENTS.md` for the conventions this application follows and the bundled skills under `.agents/skills/`.
