# Payroll Application

This repository is being migrated to the official Laravel for Go application stack. The migration target is a standard Laravel Go application using Inertia, React, and the official `shadcn/laravel-starter-kits/go-react` starter.

## Laravel Go is the canonical target

- Treat `apps/laravel-go` as the canonical application during the strangler-migration phase.
- Follow its `AGENTS.md` and the bundled `.agents/skills/` for all Laravel Go work.
- Consult the exact documentation bundled with the installed `go.laravel.com` version before using a framework API. Never infer Laravel Go APIs from Laravel PHP.
- Follow the official application structure: resource-oriented `handlers/`, `models/`, `actions/`, `jobs/`, `workflows/`, `events/`, `listeners/`, framework migrations, policies, and Inertia pages.
- Do not introduce custom repository/use-case layers or parallel framework conventions.
- Keep the shadcn starter's UI SDK components and theme as the frontend baseline. Add components through the shadcn CLI and review the generated files.

## Schema ownership during the migration

- Prisma still owns the domain schema. The Laravel Go models map the existing tables and columns, and the domain statements in its migrations are idempotent, so they do nothing on a database Prisma already migrated.
- Do not let the two schema owners drift: a change to a domain table belongs in `packages/db/prisma/schema.prisma` first, and reaches Laravel Go through the baseline migrations.
- The framework's own tables (sessions, cache, jobs) belong to Laravel Go.

## The payroll engine

- `packages/payroll-engine` is the oracle of the Go port in `apps/laravel-go/services/payroll`. It has run every payroll the employer ever paid.
- The Go port reads `services/payroll/testdata/golden.json`, a fixture the generator writes from the TypeScript engine. A change to either engine must regenerate the fixture and keep every amount equal.
- Money is centavos in an `int64`. No float ever touches an amount.
- The 13th-month release (`services.ExecuteThirteenthMonth`) prices itself on the basic pay the employees really earned: only the payslips of the disbursed regular cutoffs count, and their absences are not subtracted twice. A later release of the same year is a true-up that pays only what is still due.
- The year-end tax review (`services.YearEndReviewQueue`) is a read-only queue: a blocked row never carries a figure, and a computed tax difference is never a payment.

## The transactions of the domain

- The legacy stack ran its leave, payroll, and compliance work at the serializable or the repeatable-read level. `apps/laravel-go/services/transactions.go` keeps that: the helper raises the level of the transaction it begins with its first statement.
- A caller that already holds a transaction keeps the level of that transaction, because PostgreSQL refuses a level change inside a savepoint. The test harness wraps every test in such a transaction.
- A conflict of the database is retried three times, the way the legacy stack retried its payroll transactions. The work inside a transaction must therefore be free of side effects that cannot safely repeat.

## The writes of the framework

- `model.Update` writes only the values that differ from the model it holds. Set the value on the model after the write, or use `db.Table(...).Update(...)` when the write must happen whatever the model holds.
- A write that filters on a joined table needs a subquery: `db.Table("LoanPayment").WhereIn("payslipId", db.Table("Payslip").Select("id").Where(...))`. The framework refuses an update or a delete that carries a join.
- The Go 1.27 compiler hides a package-level declaration named `Manila`, and every later name that starts with it, from the packages that import it. The time zone of the Philippines is therefore `services.Philippine`, and its helpers are `PhilippineToday`, `PhilippineDate`, and `PhilippineYear`.

## Legacy application

- `apps/web`, `apps/api`, `packages/db`, `packages/payroll-engine`, and `packages/ui` are the legacy Next.js/NestJS/tRPC/Prisma implementation.
- Keep the legacy application working while domains are migrated incrementally.
- Do not add new features to the legacy implementation unless required for parity or rollback.
- When changing legacy Next.js code, read the relevant guide in `node_modules/next/dist/docs/` first. Next.js 16 has breaking changes and its APIs must not be assumed from earlier versions.

## Verification

Use the official Laravel Go checks for the new application:

```bash
cd apps/laravel-go
go test ./...
go vet ./...
gofmt -w .
pnpm types:check
pnpm check
pnpm build
```

Preserve the legacy repository checks until the legacy stack is removed.
