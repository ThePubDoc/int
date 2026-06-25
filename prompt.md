# Payroll Tax Engine — Build Spec

Build a modular, country-extensible payroll tax engine with a Go backend and a basic web frontend.

## Functional Requirements

1. **Monthly pay slip** — employee can view the pay slip for any month (earnings, deductions, net pay, tax for the month).
2. **Net tax paid till date** — cumulative tax deducted (TDS) across the months already processed in the current fiscal year.
3. **Projected tax for next month** — forecast of next month's tax, derived from the recurring monthly salary.
4. **Declare government tax-saving components** — employee can declare a tax-saving investment (start with one, e.g. India §80C). Declaring it recomputes taxable income and tax. Design must allow adding more components without code rewrites.
5. **Company allowances** — salary structure carries company-provided components (HRA, special/meal allowance, etc.). Extendable.
6. **Country-extensible engine** — adding a new country = implement one interface + register it. India ships first; USA included as proof of extensibility.
7. **Year view** — full fiscal-year breakdown: every month's salary components, tax paid, and deductions, plus annual totals.

## Constraints

- Backend: **Go**, standard library only.
- **No internal dtsl / golang-libraries** — zero external dependencies.
- **Basic frontend** — served by the Go binary, no build step.
- **Modular & extendable** — clean package boundaries, country logic behind an interface.

## Architecture

```
cmd/server          entry point, wires store + engine + api
internal/tax        Country interface, slab helper, registry, India + USA impls
internal/payroll    payslip / projection / year-summary computation
internal/store      in-memory employee + declarations store
internal/api        REST handlers + router + JSON envelope
web/                static UI (html / css / vanilla js)
```

### Country interface (extensibility seam)

```go
type Country interface {
    Code() string
    Name() string
    Currency() string
    FiscalYearStartMonth() time.Month
    SavingComponents() []SavingComponent      // government tax-saving options
    ComputeAnnualTax(ctx TaxContext) TaxResult // taxable income -> tax + breakdown
}
```

New country: implement the interface, `tax.Register(c)`. Done.

## API

| Method | Path | Purpose |
|--------|------|---------|
| GET  | `/api/employee` | profile, salary structure, currency, available saving components |
| GET  | `/api/payslip?month=&year=` | one month's pay slip |
| GET  | `/api/tax/summary` | net tax paid till date, projected next-month tax, projected annual tax, taxable income, slab breakdown |
| POST | `/api/declarations` | `{componentId, amount}` → recompute, return tax summary |
| GET  | `/api/year` | full fiscal-year breakdown + totals |
| GET  | `/api/countries` | registered countries (extensibility demo) |

All responses use envelope `{ "success": bool, "data": ..., "error": string|null }`.

## Tax model (India, old regime — chosen because it exercises deductions)

- Standard deduction on salary, slab tax, §87A rebate, 4% health & education cess.
- §80C tax-saving component (cap ₹1,50,000) is the first declarable component.
- Monthly TDS = projected annual tax ÷ 12.
