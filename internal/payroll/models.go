package payroll

import "time"

// ComponentKind distinguishes salary earnings from recurring deductions.
type ComponentKind string

const (
	Earning   ComponentKind = "earning"   // basic, HRA, allowances
	Deduction ComponentKind = "deduction" // statutory: provident fund, professional tax
)

// SalaryComponent is one recurring monthly line in an employee's salary
// structure. The list is open-ended so company allowances can be added freely.
type SalaryComponent struct {
	Name    string        `json:"name"`
	Kind    ComponentKind `json:"kind"`
	Monthly float64       `json:"monthly"`
	Taxable bool          `json:"taxable"`
}

// Employee holds a single employee's salary structure and tax declarations.
type Employee struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	CountryCode     string             `json:"countryCode"`
	FiscalStartYear int                `json:"fiscalStartYear"`
	Components      []SalaryComponent  `json:"components"`
	Declarations    map[string]float64 `json:"declarations"`
	// CompanyAllowances maps a country ExemptAllowance ID to the declared
	// monthly amount (e.g. book allowance ₹2,000/month).
	CompanyAllowances map[string]float64 `json:"companyAllowances"`
}

// MonthlyCompanyAllowances sums all declared company allowance amounts.
func (e Employee) MonthlyCompanyAllowances() float64 {
	var total float64
	for _, v := range e.CompanyAllowances {
		total += v
	}
	return total
}

// MonthlyGrossEarnings sums earning components plus declared company allowances.
func (e Employee) MonthlyGrossEarnings() float64 {
	var total float64
	for _, c := range e.Components {
		if c.Kind == Earning {
			total += c.Monthly
		}
	}
	return total + e.MonthlyCompanyAllowances()
}

// MonthlyStatutoryDeductions sums all deduction components.
func (e Employee) MonthlyStatutoryDeductions() float64 {
	var total float64
	for _, c := range e.Components {
		if c.Kind == Deduction {
			total += c.Monthly
		}
	}
	return total
}

// AnnualGross is the projected gross earnings for the fiscal year.
func (e Employee) AnnualGross() float64 { return e.MonthlyGrossEarnings() * 12 }

// LineItem is a named amount on a payslip.
type LineItem struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

// Payslip is one month's pay statement.
type Payslip struct {
	MonthIndex      int        `json:"monthIndex"` // 1..12 within the fiscal year
	MonthName       string     `json:"monthName"`
	CalendarMonth   time.Month `json:"calendarMonth"`
	Year            int        `json:"year"`
	Earnings        []LineItem `json:"earnings"`
	GrossEarnings   float64    `json:"grossEarnings"`
	Deductions      []LineItem `json:"deductions"` // statutory + tax
	Tax             float64    `json:"tax"`
	TotalDeductions float64    `json:"totalDeductions"`
	NetPay          float64    `json:"netPay"`
}

// TaxSummary aggregates the year-to-date and projected tax position.
type TaxSummary struct {
	Country               string     `json:"country"`
	Currency              string     `json:"currency"`
	AnnualGross           float64    `json:"annualGross"`
	TaxableIncome         float64    `json:"taxableIncome"`
	ProjectedAnnualTax    float64    `json:"projectedAnnualTax"`
	MonthlyTax            float64    `json:"monthlyTax"`
	NetTaxPaidTillDate    float64    `json:"netTaxPaidTillDate"`
	ProjectedNextMonthTax float64    `json:"projectedNextMonthTax"`
	MonthsCompleted       int        `json:"monthsCompleted"`
	CurrentMonthName      string     `json:"currentMonthName"`
	Rebate                float64    `json:"rebate"`
	Surcharge             float64    `json:"surcharge"`
	Deductions            []TaxLine  `json:"deductions"`
	Slabs                 []SlabLine `json:"slabs"`
}

// TaxLine and SlabLine mirror the tax package's breakdown for the API surface
// without leaking the tax package's types into JSON contracts.
type TaxLine struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type SlabLine struct {
	From   float64 `json:"from"`
	To     float64 `json:"to"`
	Rate   float64 `json:"rate"`
	Amount float64 `json:"amount"`
}

// YearSummary is the full fiscal-year breakdown.
type YearSummary struct {
	FinancialYear            string    `json:"financialYear"`
	Currency                 string    `json:"currency"`
	Payslips                 []Payslip `json:"payslips"`
	TotalEarnings            float64   `json:"totalEarnings"`
	TotalStatutoryDeductions float64   `json:"totalStatutoryDeductions"`
	TotalTax                 float64   `json:"totalTax"`
	TotalNetPay              float64   `json:"totalNetPay"`
}
