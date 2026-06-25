# Payroll Tax Engine

A modular, country-extensible payroll tax engine. Go backend (standard library only,
zero external dependencies) plus a self-contained web UI.

Ships with **India** (old-regime income tax, FY 2024-25 slabs) and a **United States**
federal stub that exists purely to prove the engine extends to a second country.

## Run

```bash
go run ./cmd/server          # serves on http://localhost:8080
# or
go run ./cmd/server -addr :9000 -web web
```

Open the URL in a browser. The seeded employee is an India-based salaried employee on a
₹12,00,000 annual package.

## Test

```bash
go test ./...
go test -race -cover ./...
```

Tax math and payroll computation are covered by unit tests with hand-verified values
(`internal/tax/india_test.go`, `internal/payroll/service_test.go`).

## What the UI shows

| Requirement | Where |
|-------------|-------|
| Monthly pay slip | "Monthly pay slip" panel — pick any of the 12 fiscal months |
| Net tax paid till date | "Tax position" card (cumulative TDS for elapsed months) |
| Projected tax for next month | "Tax position" card (recurring monthly TDS) |
| Declare government tax-saving component | "Tax-saving declaration" panel — §80C, recomputes live |
| Declare company allowances | "Company allowance" panel — book allowance / LTA, tax-exempt up to a cap |
| Whole-year breakdown | "Full year breakdown" table — every month + annual totals |
| Extendable to more countries | `GET /api/countries`, footer note |

## Architecture

```
cmd/server          entry point; wires store + payroll service + router
internal/tax        Country interface, progressive-slab helper, registry, India + USA
internal/payroll    payslip / projection / year-summary computation (injectable clock)
internal/store      in-memory, concurrency-safe employee + declarations
internal/api        REST handlers, router, {success,data,error} JSON envelope
web/                static UI (semantic HTML, CSS tokens, vanilla JS) — no build step
```

Layering: `api → payroll → tax`, with `store` holding state. The `tax` package has no
dependencies on the others, so tax logic is unit-testable in isolation.

## API

| Method | Path | Purpose |
|--------|------|---------|
| GET  | `/api/employee` | profile, salary structure, currency, available saving components |
| GET  | `/api/payslip?month=<1..12>` | one fiscal-month pay slip (1 = first month of the FY) |
| GET  | `/api/tax/summary` | net tax paid till date, projected next-month + annual tax, taxable income, slab breakdown |
| POST | `/api/declarations` | body `{ "componentId": "80C", "amount": 150000 }` → recompute, returns tax summary |
| POST | `/api/company-allowances` | body `{ "componentId": "BOOKS", "monthlyAmount": 2000 }` → recompute, returns tax summary |
| GET  | `/api/year` | full fiscal-year breakdown + totals |
| GET  | `/api/countries` | registered countries (extensibility demo) |

All responses use `{ "success": bool, "data": ..., "error": string|null }`.

## Adding a new country

Implement the `tax.Country` interface and register it — nothing else changes:

```go
type Country interface {
    Code() string
    Name() string
    Currency() string
    FiscalYearStartMonth() time.Month
    SavingComponents() []SavingComponent       // government tax-saving options (e.g. §80C)
    CompanyAllowances() []ExemptAllowance      // tax-exempt company perks (e.g. book allowance)
    ComputeAnnualTax(ctx TaxContext) TaxResult // taxable income -> tax + breakdown
}
```

```go
func init() { tax.Register(MyCountry{}) }
```

`applySlabs` (in `internal/tax/engine.go`) handles progressive brackets, so most countries
are just a slab table + a couple of quirks (see `india.go` for cess + §87A rebate,
`usa.go` for the minimal case).

## Tax model notes (India, old regime)

Old regime is used deliberately: it allows the §80C deduction, which makes the
"declare a tax-saving component" requirement meaningful.

- Standard deduction ₹50,000.
- Slabs: 0% / 5% / 20% / 30% (FY 2024-25, age < 60).
- §87A rebate: full rebate up to ₹5,00,000 taxable income.
- 4% health & education cess on tax after rebate.
- §80C declarable up to ₹1,50,000.
- Company allowances (book & periodicals ₹24,000/yr cap, LTA ₹60,000/yr cap) are paid as
  salary and tax-exempt up to the cap; the exempt portion is removed from taxable income.
- Monthly TDS = projected annual tax ÷ 12.

## Known simplifications (demo scope)

- Single in-memory employee; no auth, no persistence.
- Money is `float64` rounded to 2dp at boundaries (a real system would use integer minor units).
- Flat monthly TDS (annual tax ÷ 12) rather than the cumulative TDS method real payroll uses.
- USA country is a simplified single-filer federal stub (no state tax, FICA, etc.).
