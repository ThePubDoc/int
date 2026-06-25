package payroll

import (
	"testing"
	"time"
)

// demoEmployee mirrors the seeded India employee: ₹1,00,000/month gross.
func demoEmployee(decls map[string]float64) Employee {
	if decls == nil {
		decls = map[string]float64{}
	}
	return Employee{
		ID:              "test-001",
		Name:            "Test User",
		CountryCode:     "IN",
		FiscalStartYear: 2026,
		Components: []SalaryComponent{
			{Name: "Basic Salary", Kind: Earning, Monthly: 50_000, Taxable: true},
			{Name: "House Rent Allowance", Kind: Earning, Monthly: 20_000, Taxable: true},
			{Name: "Special Allowance", Kind: Earning, Monthly: 25_000, Taxable: true},
			{Name: "Meal & Travel Allowance", Kind: Earning, Monthly: 5_000, Taxable: true},
			{Name: "Provident Fund", Kind: Deduction, Monthly: 6_000},
			{Name: "Professional Tax", Kind: Deduction, Monthly: 200},
		},
		Declarations: decls,
	}
}

func TestTaxSummary_TillDateAndProjection(t *testing.T) {
	// asOf June 2026: India FY starts April 2026, so 2 months completed.
	svc := NewServiceAt(time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC))
	emp := demoEmployee(nil)

	summary, err := svc.TaxSummary(emp)
	if err != nil {
		t.Fatalf("TaxSummary: %v", err)
	}

	if summary.ProjectedAnnualTax != 163_800 {
		t.Errorf("projected annual tax = %.2f, want 163800", summary.ProjectedAnnualTax)
	}
	if summary.MonthlyTax != 13_650 {
		t.Errorf("monthly tax = %.2f, want 13650", summary.MonthlyTax)
	}
	if summary.MonthsCompleted != 2 {
		t.Errorf("months completed = %d, want 2", summary.MonthsCompleted)
	}
	if summary.NetTaxPaidTillDate != 27_300 {
		t.Errorf("net tax paid till date = %.2f, want 27300", summary.NetTaxPaidTillDate)
	}
	if summary.CurrentMonthName != "June" {
		t.Errorf("current month = %q, want June", summary.CurrentMonthName)
	}
	if summary.ProjectedNextMonthTax != 13_650 {
		t.Errorf("projected next-month tax = %.2f, want 13650", summary.ProjectedNextMonthTax)
	}
}

func TestPayslip_FiscalMonthMapping(t *testing.T) {
	svc := NewServiceAt(time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC))
	emp := demoEmployee(nil)

	// Month index 1 of an April-start fiscal year is April 2026.
	ps, err := svc.Payslip(emp, 1)
	if err != nil {
		t.Fatalf("Payslip: %v", err)
	}
	if ps.CalendarMonth != time.April || ps.Year != 2026 {
		t.Errorf("month 1 = %s %d, want April 2026", ps.CalendarMonth, ps.Year)
	}
	if ps.GrossEarnings != 100_000 {
		t.Errorf("gross = %.2f, want 100000", ps.GrossEarnings)
	}
	// Net = gross - PF - PT - TDS = 100000 - 6000 - 200 - 13650.
	if ps.NetPay != 80_150 {
		t.Errorf("net pay = %.2f, want 80150", ps.NetPay)
	}

	// Month index 12 wraps into the next calendar year (March 2027).
	ps12, _ := svc.Payslip(emp, 12)
	if ps12.CalendarMonth != time.March || ps12.Year != 2027 {
		t.Errorf("month 12 = %s %d, want March 2027", ps12.CalendarMonth, ps12.Year)
	}
}

func TestYearSummary_Totals(t *testing.T) {
	svc := NewServiceAt(time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC))
	year, err := svc.YearSummary(demoEmployee(nil))
	if err != nil {
		t.Fatalf("YearSummary: %v", err)
	}
	if len(year.Payslips) != 12 {
		t.Fatalf("payslips = %d, want 12", len(year.Payslips))
	}
	if year.TotalEarnings != 1_200_000 {
		t.Errorf("total earnings = %.2f, want 1200000", year.TotalEarnings)
	}
	if year.TotalTax != 163_800 {
		t.Errorf("total tax = %.2f, want 163800", year.TotalTax)
	}
	if year.TotalNetPay != 961_800 {
		t.Errorf("total net pay = %.2f, want 961800", year.TotalNetPay)
	}
}

func TestCompanyAllowance_ExemptBoostsTakeHome(t *testing.T) {
	svc := NewServiceAt(time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC))
	emp := demoEmployee(nil)
	emp.CompanyAllowances = map[string]float64{"BOOKS": 2_000} // ₹2,000/month, fully exempt

	summary, err := svc.TaxSummary(emp)
	if err != nil {
		t.Fatalf("TaxSummary: %v", err)
	}
	// Gross rises by 12 × 2,000 but the allowance is fully exempt, so taxable
	// income and tax are unchanged vs the plain salary.
	if summary.AnnualGross != 1_224_000 {
		t.Errorf("annual gross = %.2f, want 1224000", summary.AnnualGross)
	}
	if summary.TaxableIncome != 1_150_000 {
		t.Errorf("taxable = %.2f, want 1150000", summary.TaxableIncome)
	}
	if summary.ProjectedAnnualTax != 163_800 {
		t.Errorf("annual tax = %.2f, want 163800 (exempt allowance)", summary.ProjectedAnnualTax)
	}

	ps, _ := svc.Payslip(emp, 1)
	if ps.GrossEarnings != 102_000 {
		t.Errorf("gross = %.2f, want 102000", ps.GrossEarnings)
	}
	// Net = 102000 - 6000 PF - 200 PT - 13650 TDS = 82150 (₹2,000 more, tax-free).
	if ps.NetPay != 82_150 {
		t.Errorf("net pay = %.2f, want 82150", ps.NetPay)
	}
	if !hasEarning(ps, "Book & Periodicals Allowance", 2_000) {
		t.Errorf("payslip missing book allowance earning: %+v", ps.Earnings)
	}
}

func TestCompanyAllowance_OverLimitIsTaxed(t *testing.T) {
	svc := NewServiceAt(time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC))
	emp := demoEmployee(nil)
	emp.CompanyAllowances = map[string]float64{"BOOKS": 3_000} // 36k/yr, only 24k exempt

	summary, _ := svc.TaxSummary(emp)
	if summary.TaxableIncome != 1_162_000 {
		t.Errorf("taxable = %.2f, want 1162000", summary.TaxableIncome)
	}
	if summary.ProjectedAnnualTax <= 163_800 {
		t.Errorf("over-limit allowance should raise tax above 163800, got %.2f", summary.ProjectedAnnualTax)
	}
}

func hasEarning(ps Payslip, name string, amount float64) bool {
	for _, e := range ps.Earnings {
		if e.Name == name && e.Amount == amount {
			return true
		}
	}
	return false
}

func TestDeclarationLowersProjectedTax(t *testing.T) {
	svc := NewServiceAt(time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC))

	base, _ := svc.TaxSummary(demoEmployee(nil))
	declared, _ := svc.TaxSummary(demoEmployee(map[string]float64{"80C": 150_000}))

	if declared.ProjectedAnnualTax >= base.ProjectedAnnualTax {
		t.Errorf("80C declaration should lower projected tax: %.2f vs %.2f",
			declared.ProjectedAnnualTax, base.ProjectedAnnualTax)
	}
}
