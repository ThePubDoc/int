package tax

import "testing"

func TestIndiaTax_With80C(t *testing.T) {
	// Arrange
	in := India{}
	ctx := TaxContext{
		AnnualGross:  1_200_000,
		Declarations: map[string]Money{"80C": 150_000},
	}

	// Act
	got := in.ComputeAnnualTax(ctx)

	// Assert: 1.2M - 50k std - 150k 80C = 1.0M taxable.
	// 5% on 250k + 20% on 500k = 112,500 base; +4% cess = 117,000.
	if got.TaxableIncome != 1_000_000 {
		t.Errorf("taxable income = %.2f, want 1000000", got.TaxableIncome)
	}
	if got.BaseTax != 112_500 {
		t.Errorf("base tax = %.2f, want 112500", got.BaseTax)
	}
	if got.AnnualTax != 117_000 {
		t.Errorf("annual tax = %.2f, want 117000", got.AnnualTax)
	}
}

func TestIndiaTax_DeclaringComponentLowersTax(t *testing.T) {
	in := India{}
	base := TaxContext{AnnualGross: 1_200_000, Declarations: map[string]Money{}}
	withDecl := TaxContext{AnnualGross: 1_200_000, Declarations: map[string]Money{"80C": 150_000}}

	noDecl := in.ComputeAnnualTax(base)
	declared := in.ComputeAnnualTax(withDecl)

	if noDecl.AnnualTax != 163_800 {
		t.Errorf("no-declaration annual tax = %.2f, want 163800", noDecl.AnnualTax)
	}
	if declared.AnnualTax >= noDecl.AnnualTax {
		t.Errorf("declaring 80C should lower tax: %.2f vs %.2f", declared.AnnualTax, noDecl.AnnualTax)
	}
}

func TestIndiaTax_87ARebate(t *testing.T) {
	in := India{}
	// 500k gross - 50k std = 450k taxable -> 10k base tax, fully rebated.
	got := in.ComputeAnnualTax(TaxContext{AnnualGross: 500_000})

	if got.Rebate != 10_000 {
		t.Errorf("rebate = %.2f, want 10000", got.Rebate)
	}
	if got.AnnualTax != 0 {
		t.Errorf("annual tax = %.2f, want 0 (rebate)", got.AnnualTax)
	}
}

func TestIndia80CCappedAtLimit(t *testing.T) {
	in := India{}
	over := in.ComputeAnnualTax(TaxContext{AnnualGross: 1_200_000, Declarations: map[string]Money{"80C": 500_000}})
	atLimit := in.ComputeAnnualTax(TaxContext{AnnualGross: 1_200_000, Declarations: map[string]Money{"80C": 150_000}})

	if over.AnnualTax != atLimit.AnnualTax {
		t.Errorf("80C over limit %.2f should equal at-limit %.2f", over.AnnualTax, atLimit.AnnualTax)
	}
}

func TestIndiaExemptAllowance_WithinLimitFullyExempt(t *testing.T) {
	in := India{}
	// Base 12L + 24k book allowance, all exempt (limit 24k) -> taxable unchanged
	// vs a plain 12L salary, so tax is identical.
	withAllowance := in.ComputeAnnualTax(TaxContext{
		AnnualGross:      1_224_000,
		ExemptAllowances: map[string]Money{"BOOKS": 24_000},
	})
	plain := in.ComputeAnnualTax(TaxContext{AnnualGross: 1_200_000})

	if withAllowance.TaxableIncome != 1_150_000 {
		t.Errorf("taxable = %.2f, want 1150000", withAllowance.TaxableIncome)
	}
	if withAllowance.AnnualTax != plain.AnnualTax {
		t.Errorf("fully-exempt allowance should not change tax: %.2f vs %.2f",
			withAllowance.AnnualTax, plain.AnnualTax)
	}
}

func TestIndiaExemptAllowance_CappedAtLimit(t *testing.T) {
	in := India{}
	// 36k declared but book allowance limit is 24k -> only 24k exempt.
	got := in.ComputeAnnualTax(TaxContext{
		AnnualGross:      1_236_000,
		ExemptAllowances: map[string]Money{"BOOKS": 36_000},
	})
	if got.TaxableIncome != 1_162_000 {
		t.Errorf("taxable = %.2f, want 1162000 (cap applied)", got.TaxableIncome)
	}
}

func TestUSATax_With401k(t *testing.T) {
	us := USA{}
	// 100k - 14.6k std - 23k 401k = 62.4k taxable.
	// 10% on 11.6k + 12% on 35.55k + 22% on 15.25k = 8781.
	got := us.ComputeAnnualTax(TaxContext{AnnualGross: 100_000, Declarations: map[string]Money{"401K": 23_000}})

	if got.TaxableIncome != 62_400 {
		t.Errorf("taxable = %.2f, want 62400", got.TaxableIncome)
	}
	if got.AnnualTax != 8_781 {
		t.Errorf("annual tax = %.2f, want 8781", got.AnnualTax)
	}
}

func TestRegistry(t *testing.T) {
	if _, err := Get("IN"); err != nil {
		t.Errorf("India not registered: %v", err)
	}
	if _, err := Get("US"); err != nil {
		t.Errorf("USA not registered: %v", err)
	}
	if _, err := Get("ZZ"); err == nil {
		t.Error("expected error for unregistered country")
	}
	if len(All()) < 2 {
		t.Errorf("registry has %d countries, want >= 2", len(All()))
	}
}
