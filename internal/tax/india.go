package tax

import "time"

func init() { Register(India{}) }

// India implements the old-regime individual income tax (FY 2024-25, age < 60).
// The old regime is used here deliberately: it allows the §80C deduction, which
// is what makes the "declare a tax-saving component" requirement meaningful.
type India struct{}

const (
	inStandardDeduction = 50_000.0
	in80CLimit          = 150_000.0
	inRebateThreshold   = 500_000.0 // §87A: full rebate up to this taxable income
	inRebateCap         = 12_500.0
	inCessRate          = 0.04 // health & education cess
)

func (India) Code() string                     { return "IN" }
func (India) Name() string                     { return "India" }
func (India) Currency() string                 { return "INR" }
func (India) FiscalYearStartMonth() time.Month { return time.April }

func (India) SavingComponents() []SavingComponent {
	return []SavingComponent{
		{
			ID:          "80C",
			Name:        "Section 80C",
			Description: "PF, ELSS, life insurance, PPF and similar investments.",
			Limit:       in80CLimit,
		},
	}
}

func (India) CompanyAllowances() []ExemptAllowance {
	return []ExemptAllowance{
		{
			ID:          "BOOKS",
			Name:        "Book & Periodicals Allowance",
			Description: "Reimbursement for books, journals and periodicals; exempt against bills.",
			AnnualLimit: 24_000,
		},
		{
			ID:          "LTA",
			Name:        "Leave Travel Allowance",
			Description: "Travel within India; exempt up to the prescribed limit.",
			AnnualLimit: 60_000,
		},
	}
}

func (India) slabs() []Slab {
	return []Slab{
		{UpTo: 250_000, Rate: 0.00},
		{UpTo: 500_000, Rate: 0.05},
		{UpTo: 1_000_000, Rate: 0.20},
		{UpTo: 0, Rate: 0.30},
	}
}

func (in India) ComputeAnnualTax(ctx TaxContext) TaxResult {
	deductions := []AppliedDeduction{
		{Name: "Standard Deduction", Amount: Round2(min(inStandardDeduction, ctx.AnnualGross))},
	}
	if declared := ctx.Declarations["80C"]; declared > 0 {
		deductions = append(deductions, AppliedDeduction{
			Name:   "Section 80C",
			Amount: Round2(min(declared, in80CLimit)),
		})
	}
	exempt, _ := exemptDeductions(ctx.ExemptAllowances, in.CompanyAllowances())
	deductions = append(deductions, exempt...)

	var totalDeductions Money
	for _, d := range deductions {
		totalDeductions += d.Amount
	}

	taxable := nonNeg(ctx.AnnualGross - totalDeductions)
	baseTax, slabs := applySlabs(taxable, in.slabs())

	var rebate Money
	if taxable <= inRebateThreshold {
		rebate = min(baseTax, inRebateCap)
	}
	afterRebate := nonNeg(baseTax - rebate)
	cess := afterRebate * inCessRate

	return TaxResult{
		GrossIncome:   Round2(ctx.AnnualGross),
		Deductions:    deductions,
		TaxableIncome: Round2(taxable),
		Slabs:         slabs,
		BaseTax:       Round2(baseTax),
		Rebate:        Round2(rebate),
		Surcharge:     Round2(cess),
		AnnualTax:     Round2(afterRebate + cess),
	}
}
