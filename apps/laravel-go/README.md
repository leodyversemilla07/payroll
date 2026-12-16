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

- `models/` maps the existing `"User"`, `"Organization"`, and `"MfaTicket"` tables, keeping their original column names (`db:"passwordHash"`, `db:"organizationId"`, …).
- The migrations in `database/migrations/` create the framework's own tables (sessions, cache, jobs) and a first slice of the domain baseline. The domain statements are written to be idempotent, so they do nothing on a database Prisma already migrated and build the schema on a fresh or test database.
- When the schema changes hands, the domain statements are replaced with the schema builder's own definitions.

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
