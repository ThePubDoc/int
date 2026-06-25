package payroll

import (
	"fmt"
	"time"

	"taxengine/internal/tax"
)

// Service computes payslips, tax summaries and year breakdowns for an employee.
// The reference time (asOf) is injectable so tests are deterministic.
type Service struct {
	asOf time.Time
}

// NewService builds a service anchored to the current time.
func NewService() *Service { return &Service{asOf: time.Now()} }

// NewServiceAt builds a service anchored to a fixed time (for tests).
func NewServiceAt(t time.Time) *Service { return &Service{asOf: t} }

// fiscalMonth resolves the calendar month and year for a 1-based fiscal month
// index, given the fiscal-year start month and start year.
func fiscalMonth(start time.Month, startYear, index1 int) (time.Month, int) {
	monthVal := int(start) + (index1 - 1)
	year := startYear
	if monthVal > 12 {
		monthVal -= 12
		year++
	}
	return time.Month(monthVal), year
}

// fiscalLabel renders a human-readable fiscal-year label.
func fiscalLabel(start time.Month, startYear int) string {
	if start == time.January {
		return fmt.Sprintf("%d", startYear)
	}
	return fmt.Sprintf("FY%d-%02d", startYear, (startYear+1)%100)
}

// monthsCompleted counts fiscal months that have fully elapsed before asOf.
// If asOf falls outside the fiscal year, it clamps to [0, 12].
func (s *Service) monthsCompleted(start time.Month, startYear int) int {
	fyStart := time.Date(startYear, start, 1, 0, 0, 0, 0, time.UTC)
	if s.asOf.Before(fyStart) {
		return 0
	}
	months := (s.asOf.Year()-startYear)*12 + (int(s.asOf.Month()) - int(start))
	if months < 0 {
		return 0
	}
	if months > 12 {
		return 12
	}
	return months
}

// computeTax runs the country engine for an employee and returns the result
// plus the per-month TDS.
func (s *Service) computeTax(emp Employee) (tax.Country, tax.TaxResult, float64, error) {
	country, err := tax.Get(emp.CountryCode)
	if err != nil {
		return nil, tax.TaxResult{}, 0, err
	}
	res := country.ComputeAnnualTax(tax.TaxContext{
		AnnualGross:      emp.AnnualGross(),
		Declarations:     emp.Declarations,
		ExemptAllowances: annualize(emp.CompanyAllowances),
	})
	monthlyTax := tax.Round2(res.AnnualTax / 12)
	return country, res, monthlyTax, nil
}

// Profile describes an employee's country context for the UI.
type Profile struct {
	Country           string                `json:"country"`
	Currency          string                `json:"currency"`
	FinancialYear     string                `json:"financialYear"`
	SavingComponents  []tax.SavingComponent `json:"savingComponents"`
	CompanyComponents []tax.ExemptAllowance `json:"companyComponents"`
}

// Profile resolves the country-specific context for an employee.
func (s *Service) Profile(emp Employee) (Profile, error) {
	country, err := tax.Get(emp.CountryCode)
	if err != nil {
		return Profile{}, err
	}
	return Profile{
		Country:           country.Name(),
		Currency:          country.Currency(),
		FinancialYear:     fiscalLabel(country.FiscalYearStartMonth(), emp.FiscalStartYear),
		SavingComponents:  country.SavingComponents(),
		CompanyComponents: country.CompanyAllowances(),
	}, nil
}

// Payslip builds the pay statement for a 1-based fiscal month index.
func (s *Service) Payslip(emp Employee, monthIndex int) (Payslip, error) {
	if monthIndex < 1 || monthIndex > 12 {
		return Payslip{}, fmt.Errorf("month index %d out of range 1..12", monthIndex)
	}
	country, _, monthlyTax, err := s.computeTax(emp)
	if err != nil {
		return Payslip{}, err
	}
	return s.buildPayslip(emp, country, monthIndex, monthlyTax), nil
}

func (s *Service) buildPayslip(emp Employee, country tax.Country, monthIndex int, monthlyTax float64) Payslip {
	calMonth, year := fiscalMonth(country.FiscalYearStartMonth(), emp.FiscalStartYear, monthIndex)

	var earnings []LineItem
	var deductions []LineItem
	var gross, statutory float64
	for _, c := range emp.Components {
		switch c.Kind {
		case Earning:
			earnings = append(earnings, LineItem{Name: c.Name, Amount: tax.Round2(c.Monthly)})
			gross += c.Monthly
		case Deduction:
			deductions = append(deductions, LineItem{Name: c.Name, Amount: tax.Round2(c.Monthly)})
			statutory += c.Monthly
		}
	}
	// Declared company allowances are paid as earnings (in country order).
	for _, a := range country.CompanyAllowances() {
		if amount := emp.CompanyAllowances[a.ID]; amount > 0 {
			earnings = append(earnings, LineItem{Name: a.Name, Amount: tax.Round2(amount)})
			gross += amount
		}
	}

	deductions = append(deductions, LineItem{Name: "Income Tax (TDS)", Amount: monthlyTax})
	totalDeductions := tax.Round2(statutory + monthlyTax)

	return Payslip{
		MonthIndex:      monthIndex,
		MonthName:       calMonth.String(),
		CalendarMonth:   calMonth,
		Year:            year,
		Earnings:        earnings,
		GrossEarnings:   tax.Round2(gross),
		Deductions:      deductions,
		Tax:             monthlyTax,
		TotalDeductions: totalDeductions,
		NetPay:          tax.Round2(gross - totalDeductions),
	}
}

// TaxSummary computes the year-to-date and projected tax position.
func (s *Service) TaxSummary(emp Employee) (TaxSummary, error) {
	country, res, monthlyTax, err := s.computeTax(emp)
	if err != nil {
		return TaxSummary{}, err
	}
	completed := s.monthsCompleted(country.FiscalYearStartMonth(), emp.FiscalStartYear)
	currentMonth, _ := fiscalMonth(country.FiscalYearStartMonth(), emp.FiscalStartYear, completed+1)

	return TaxSummary{
		Country:               country.Name(),
		Currency:              country.Currency(),
		AnnualGross:           res.GrossIncome,
		TaxableIncome:         res.TaxableIncome,
		ProjectedAnnualTax:    res.AnnualTax,
		MonthlyTax:            monthlyTax,
		NetTaxPaidTillDate:    tax.Round2(monthlyTax * float64(completed)),
		ProjectedNextMonthTax: monthlyTax,
		MonthsCompleted:       completed,
		CurrentMonthName:      currentMonth.String(),
		Rebate:                res.Rebate,
		Surcharge:             res.Surcharge,
		Deductions:            toTaxLines(res.Deductions),
		Slabs:                 toSlabLines(res.Slabs),
	}, nil
}

// YearSummary builds the full 12-month fiscal-year breakdown with totals.
func (s *Service) YearSummary(emp Employee) (YearSummary, error) {
	country, _, monthlyTax, err := s.computeTax(emp)
	if err != nil {
		return YearSummary{}, err
	}

	out := YearSummary{
		FinancialYear: fiscalLabel(country.FiscalYearStartMonth(), emp.FiscalStartYear),
		Currency:      country.Currency(),
	}
	for i := 1; i <= 12; i++ {
		ps := s.buildPayslip(emp, country, i, monthlyTax)
		out.Payslips = append(out.Payslips, ps)
		out.TotalEarnings += ps.GrossEarnings
		out.TotalStatutoryDeductions += ps.TotalDeductions - ps.Tax
		out.TotalTax += ps.Tax
		out.TotalNetPay += ps.NetPay
	}
	out.TotalEarnings = tax.Round2(out.TotalEarnings)
	out.TotalStatutoryDeductions = tax.Round2(out.TotalStatutoryDeductions)
	out.TotalTax = tax.Round2(out.TotalTax)
	out.TotalNetPay = tax.Round2(out.TotalNetPay)
	return out, nil
}

// annualize converts a map of monthly amounts to annual amounts.
func annualize(monthly map[string]float64) map[string]float64 {
	if len(monthly) == 0 {
		return nil
	}
	out := make(map[string]float64, len(monthly))
	for k, v := range monthly {
		out[k] = v * 12
	}
	return out
}

func toTaxLines(in []tax.AppliedDeduction) []TaxLine {
	out := make([]TaxLine, 0, len(in))
	for _, d := range in {
		out = append(out, TaxLine{Name: d.Name, Amount: d.Amount})
	}
	return out
}

func toSlabLines(in []tax.SlabCharge) []SlabLine {
	out := make([]SlabLine, 0, len(in))
	for _, s := range in {
		out = append(out, SlabLine{From: s.From, To: s.To, Rate: s.Rate, Amount: s.Amount})
	}
	return out
}
