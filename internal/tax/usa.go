package tax

import "time"

func init() { Register(USA{}) }

// USA implements a simplified 2024 federal income tax for a single filer.
// It exists to prove the engine extends to a second country with different
// rules (calendar fiscal year, no cess/rebate, a different saving component)
// purely by implementing the Country interface and registering.
type USA struct{}

const (
	usStandardDeduction = 14_600.0
	us401kLimit         = 23_000.0
)

func (USA) Code() string                     { return "US" }
func (USA) Name() string                     { return "United States" }
func (USA) Currency() string                 { return "USD" }
func (USA) FiscalYearStartMonth() time.Month { return time.January }

func (USA) SavingComponents() []SavingComponent {
	return []SavingComponent{
		{
			ID:          "401K",
			Name:        "401(k) contribution",
			Description: "Pre-tax retirement contribution that reduces taxable income.",
			Limit:       us401kLimit,
		},
	}
}

func (USA) CompanyAllowances() []ExemptAllowance {
	return []ExemptAllowance{
		{
			ID:          "COMMUTER",
			Name:        "Commuter Benefits",
			Description: "Pre-tax transit and parking benefits.",
			AnnualLimit: 3_780,
		},
	}
}

func (USA) slabs() []Slab {
	return []Slab{
		{UpTo: 11_600, Rate: 0.10},
		{UpTo: 47_150, Rate: 0.12},
		{UpTo: 100_525, Rate: 0.22},
		{UpTo: 191_950, Rate: 0.24},
		{UpTo: 243_725, Rate: 0.32},
		{UpTo: 609_350, Rate: 0.35},
		{UpTo: 0, Rate: 0.37},
	}
}

func (us USA) ComputeAnnualTax(ctx TaxContext) TaxResult {
	deductions := []AppliedDeduction{
		{Name: "Standard Deduction", Amount: Round2(min(usStandardDeduction, ctx.AnnualGross))},
	}
	if declared := ctx.Declarations["401K"]; declared > 0 {
		deductions = append(deductions, AppliedDeduction{
			Name:   "401(k) contribution",
			Amount: Round2(min(declared, us401kLimit)),
		})
	}
	exempt, _ := exemptDeductions(ctx.ExemptAllowances, us.CompanyAllowances())
	deductions = append(deductions, exempt...)

	var totalDeductions Money
	for _, d := range deductions {
		totalDeductions += d.Amount
	}

	taxable := nonNeg(ctx.AnnualGross - totalDeductions)
	baseTax, slabs := applySlabs(taxable, us.slabs())

	return TaxResult{
		GrossIncome:   Round2(ctx.AnnualGross),
		Deductions:    deductions,
		TaxableIncome: Round2(taxable),
		Slabs:         slabs,
		BaseTax:       Round2(baseTax),
		AnnualTax:     Round2(baseTax),
	}
}
