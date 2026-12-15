#!/usr/bin/env node
/**
 * Fails when the database produced by the migration chain has drifted from
 * `prisma/schema.prisma`.
 *
 * `prisma migrate deploy` only replays the SQL that is already committed. If
 * somebody edits the Prisma schema without adding a migration, every deploy
 * still succeeds and the mismatch is discovered in production, when Prisma
 * refuses the first query that touches the changed column. This check closes
 * that gap: it compares the migrated database against the datamodel and
 * fails the build when the two disagree.
 *
 * Exit codes:
 *   0 - the migrated schema matches `schema.prisma`
 *   1 - schema drift, or the comparison could not be performed
 *
 * Usage: node scripts/check-schema-drift.mjs
 * Requires DATABASE_URL to point at the already-migrated database.
 */

import { spawnSync } from "node:child_process";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

const require = createRequire(import.meta.url);
const packageRoot = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);

const databaseUrl = process.env.DATABASE_URL;
if (!databaseUrl) {
  console.error(
    "check-schema-drift: DATABASE_URL is not set. Point it at the migrated database.",
  );
  process.exit(1);
}

const prismaCli = require.resolve("prisma/build/index.js");
const schemaPath = path.join(packageRoot, "prisma", "schema.prisma");

const result = spawnSync(
  process.execPath,
  [
    prismaCli,
    "migrate",
    "diff",
    "--from-url",
    databaseUrl,
    "--to-schema-datamodel",
    schemaPath,
    "--exit-code",
  ],
  { cwd: packageRoot, encoding: "utf8", env: process.env },
);

if (result.error) {
  console.error(
    `check-schema-drift: failed to run prisma: ${result.error.message}`,
  );
  process.exit(1);
}

const stdout = result.stdout ?? "";
const stderr = result.stderr ?? "";
const exitCode = result.status ?? 1;

// prisma migrate diff --exit-code:
//   0 = no difference, 1 = error, 2 = difference found.
if (exitCode === 0) {
  console.log(
    "Schema check passed: the migrated database matches prisma/schema.prisma.",
  );
  process.exit(0);
}

if (exitCode === 2) {
  console.error(
    [
      "Schema drift detected: the database produced by the migration chain does",
      "not match prisma/schema.prisma.",
      "",
      "Either add a migration for the schema change, or revert the schema change:",
      "",
      "  pnpm --filter @workspace/db exec prisma migrate dev --name <change>",
      "",
      "Diff reported by prisma:",
      stdout.trim() || stderr.trim(),
    ].join("\n"),
  );
  process.exit(1);
}

console.error("check-schema-drift: the schema comparison failed to run.");
if (stderr.trim()) console.error(stderr.trim());
if (stdout.trim()) console.error(stdout.trim());
process.exit(1);
