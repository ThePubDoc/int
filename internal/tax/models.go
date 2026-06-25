package tax

// Money is a currency amount expressed in major units (e.g. rupees, dollars).
// Kept as float64 for demo simplicity; all engine outputs are rounded to 2dp
// at computation boundaries via Round2.
type Money = float64

// SavingComponent describes a government-provided tax-saving option an employee
// can declare (e.g. India §80C). Limit is the maximum deductible amount.
type SavingComponent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Limit       Money  `json:"limit"`
}

// ExemptAllowance describes a company-provided allowance (e.g. book &
// periodicals allowance) whose value is tax-exempt up to AnnualLimit. The
// allowance is paid to the employee as salary but its exempt portion is removed
// from taxable income. Exemption is country tax law, so countries own the list.
type ExemptAllowance struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	AnnualLimit Money  `json:"annualLimit"`
}

// TaxContext is the input to a country's tax computation.
type TaxContext struct {
	// AnnualGross is the projected gross salary income for the fiscal year,
	// including any declared company allowances.
	AnnualGross Money
	// Declarations maps a SavingComponent ID to the declared annual amount.
	Declarations map[string]Money
	// ExemptAllowances maps an ExemptAllowance ID to the declared annual amount.
	ExemptAllowances map[string]Money
}

// SlabCharge is one line of the marginal-slab breakdown.
type SlabCharge struct {
	From   Money `json:"from"`
	To     Money `json:"to"` // 0 == no upper bound
	Rate   Money `json:"rate"`
	Amount Money `json:"amount"`
}

// AppliedDeduction records a deduction the engine applied to gross income.
type AppliedDeduction struct {
	Name   string `json:"name"`
	Amount Money  `json:"amount"`
}

// TaxResult is the output of a country's tax computation.
type TaxResult struct {
	GrossIncome   Money              `json:"grossIncome"`
	Deductions    []AppliedDeduction `json:"deductions"`
	TaxableIncome Money              `json:"taxableIncome"`
	Slabs         []SlabCharge       `json:"slabs"`
	BaseTax       Money              `json:"baseTax"`
	Rebate        Money              `json:"rebate"`
	Surcharge     Money              `json:"surcharge"` // cess / surcharge / other add-ons
	AnnualTax     Money              `json:"annualTax"`
}
