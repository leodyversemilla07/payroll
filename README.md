# Payroll

A Philippine payroll platform: a standard [Laravel for Go](https://laravel.com/go/docs) application with an Inertia v3 + React 19 frontend, built from the official [`shadcn/laravel-starter-kits`](https://github.com/shadcn-laravel-starter-kits) `go-react` starter.

It replaces the legacy Next.js 16 + NestJS 11 + tRPC 11 + Prisma 6 stack, which has been removed. The application lives at the root of the repository and owns its own schema.

> [!WARNING]
> Under active development. Authentication, tenant-scoped authorization, audit logging, the payroll engine, and the compliance worksheets are implemented, but final regulatory validation is not complete. **Do not use this for live payroll.** See [docs/validation-gates.md](docs/validation-gates.md).

## Requirements

- Go 1.27+
- Node 24+
- PostgreSQL 16+ (the local one of WSL: `scripts/start-local-db.ps1`)
- Redis 7+ (the cache and the queues)

There is no Docker in this project: every service runs natively.

## Getting started

```bash
cp .env.example .env        # PowerShell: Copy-Item .env.example .env
# set DATABASE_URL, then:
go run . key:generate
go run . migrate
go run . db:seed
npm install
npm run build      # or: npm run dev, for the Vite dev server
go run . serve --host 127.0.0.1 --port 8000
```

The portal is then at <http://127.0.0.1:8000>.

The commands of the application:

```bash
go run . route:list         # the routes of the application
go run . migrate            # the migrations
go run . db:seed            # the seeders
go run . queue:work         # the worker of the queues
```

## What the application does today

| Area | Where |
| --- | --- |
| The authentication: sign in, MFA, the sessions, the password reset | `handlers/sessions`, `handlers/mfa`, `handlers/passwords` |
| The second factor of an account: the self-service MFA setup on the security page | `handlers/mfa/enrollment.go` |
| The accounts of the organization: the HR creates them, changes their access, and links them to an employee | `handlers/users`, `services/users.go` |
| My profile: the signed-in account and the employee record it acts for | `handlers/profile` |
| The authorization: the roles and the policies of every action | `models/role.go`, `policies/` |
| The employees, their departments, and their branches | `handlers/employees` |
| The registration of the employees and their compensation profile | `handlers/employees/writes.go`, `services/employees.go` |
| The deletion of an employee who has no account and no payroll records | `services/employees.go` |
| The preview of the final pay of an employee | `services/finalpay.go` |
| The notifications of the user | `handlers/notifications` |
| The holiday calendar and the work schedules | `handlers/holidays` |
| The writing of the holiday calendar and of the working patterns | `services/holidays.go`, `services/workschedules.go` |
| The leave balances and the leave requests | `handlers/leaves` |
| The allocation of the leave credits and their attestations | `services/leavecredits.go` |
| The leave policies, the accrual and the carryover of the credits | `services/leavepolicies.go` |
| The withdrawal of a leave request, the reversal of an approval, and the preview of the leave conversion | `services/leavecancellation.go` |
| The attendance of the employees | `handlers/timekeeping` |
| The punches, the corrections, and the biometric import of the attendance | `services/attendancewrites.go`, `services/payroll/biometrics.go` |
| The loans, their amortization, the summary, and the filter of the list | `handlers/loans`, `services/loans.go` |
| The enrollment of the loans, their payments, and their closing | `services/loans.go` |
| The payroll runs and the payslips | `handlers/payroll` |
| The recomputation of a payroll run without writing | `services/shadowrun.go`, `commands/shadowrun.go` |
| The document of a payslip | `services/payslippdf.go` |
| The documents of a payroll run: the batch generation and the ZIP bundle | `services/runpayslips.go` |
| The payslip email: the protected PDF queued to the employee | `services/payslipemail.go`, `mails/payslip.go` |
| The document of the year-end tax worksheet | `services/bir2316pdf.go` |
| The cutoff of the month and its readiness score | `services/cutoffscheduler.go` |
| The bank transmittal of a run (BDO, BPI, UnionBank, Metrobank) | `handlers/payroll/transmittal.go`, `services/banktransmittal.go` |
| The year-end tax review and the compliance worksheets | `handlers/compliance`, `services/yearendtax.go` |
| The compliance evidence: the prior-employer declarations, the documents of the previous employers, the remittance references, the settlements, and the certificates | `handlers/compliance/evidence.go`, `services/evidence.go`, `services/corrections.go` |
| The source documents stored behind the evidence | `handlers/compliance/documents.go`, `services/compliancedocuments.go` |
| The monthly withholding summary, the BIR 1604-C alphalist, and the DOLE 13th-month report | `handlers/compliance`, `services/withholding.go`, `services/alphalist.go`, `services/dolereport.go` |

## The payroll engine

`services/payroll` is the engine of the platform: the withholding tax of the TRAIN tables, the statutory contributions of SSS, PhilHealth and Pag-IBIG, the de minimis benefits, the DOLE premiums, the 13th-month pay, the SIL conversion of the leave, and the final pay of a separation.

The engine is proven by the golden fixture at `services/payroll/testdata/golden.json`: the legacy TypeScript engine produced it over a wide range of inputs, and the Go tests compare every amount with it. Money is centavos in an `int64`, and no float ever touches an amount.

## The shadow run of a payroll

`payroll:shadow-run` recomputes a payroll run and compares every amount with the payslips that were written. It writes nothing: it reads the attendance, the pay, the allowances, and the loans of the cutoff, calculates the payslips again, and reports every amount that does not match.

```
laravel payroll:shadow-run --run=<run-id>
laravel payroll:shadow-run --cutoff-start=2026-09-01 --cutoff-end=2026-09-15
```

The command is a review tool. It says where the recomputation and the recorded run disagree, and it never says that a payroll was correct. A difference is a question to answer — a change to the attendance, the pay, or an allowance after the run — not proof that the recorded run was wrong.

## The transactions of the domain

The leave, payroll, and compliance work runs at the serializable or the repeatable-read level, and a conflict of the database is retried three times. `services/transactions.go` holds the helpers.

## The infrastructure

| Service | What it carries |
| --- | --- |
| PostgreSQL | the database, the sessions, and the schema of the domain |
| Redis | the cache (database 1) and the queues (database 2), so clearing the cache never erases pending jobs |
| The object storage | the documents of the employer: the payslips and the exports of the regulators. The local disk is the fallback when the bucket is empty |
| The mail | the messages of the portal |

The queues are `default`, `documents`, `mail`, `exports`, and `scheduled`.

## The development

```bash
npm run dev         # the server, the queue worker, and the Vite dev server
npm run check       # the linter and the formatter of the frontend
npm run types:check # the types of the frontend
go test ./...        # the tests of the application
go vet ./...         # the static analysis
```

The rules of the repository live in [docs/architecture.md](docs/architecture.md), and the guide of the framework in [AGENTS.md](AGENTS.md) with its skills under `.agents/skills/`.
