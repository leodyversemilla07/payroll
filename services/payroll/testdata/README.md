# The golden fixture of the payroll engine

`golden.json` holds the answers of the payroll engine to a wide range of inputs: the withholding tax of every bracket, the annualization of the tax, the statutory contributions, the de minimis benefits, the payroll scenarios, the monetization of the leave, the final pay, the 13th-month pay, the BIR 2316 worksheet, the BIR 1604-C alphalist, and the DOLE 13th-month report.

## Where it comes from

The fixture was produced by the TypeScript engine of the legacy stack, the oracle that had run every payroll the employer ever paid. The Go port was written against it, and the Go tests compare every amount with the fixture: a single centavo of difference fails the build.

The legacy engine has left the repository, so the fixture cannot be regenerated here anymore. It stays as the proof of the parity, and the history keeps the oracle:

```bash
# The engine of the legacy stack, as it was when the fixture was written:
git show 70d527f^:packages/payroll-engine/src/index.ts

# The generator that produced the fixture:
git show 70d527f^:apps/laravel-go/services/payroll/testdata/generate-golden.cjs
```

## How it is used

The tests of `services/payroll` read the fixture and compare their results with it:

- `payroll_test.go` — the withholding tax, the annual tax, the reconciliation, the statutory contributions, the de minimis benefits, the payroll scenarios, the monetization of the leave, the final pay, the 13th-month pay, the BIR 2316 worksheet, the BIR 1604-C alphalist, and the DOLE report.
- `scenarios_test.go` — the payroll scenarios of the fixture.
- `final_pay_test.go` — the final pay of the fixture.

When the engine changes, the fixture changes with it, and the change is compared with the oracle before it is committed.
