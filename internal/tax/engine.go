package tax

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// Country is the single seam new tax jurisdictions implement. Add a country by
// satisfying this interface and calling Register — no other code changes.
type Country interface {
	Code() string
	Name() string
	Currency() string
	FiscalYearStartMonth() time.Month
	SavingComponents() []SavingComponent
	CompanyAllowances() []ExemptAllowance
	ComputeAnnualTax(ctx TaxContext) TaxResult
}

var (
	mu       sync.RWMutex
	registry = map[string]Country{}
)

// Register adds a country to the global registry. Safe for concurrent use.
func Register(c Country) {
	mu.Lock()
	defer mu.Unlock()
	registry[c.Code()] = c
}

// Get returns a registered country by code.
func Get(code string) (Country, error) {
	mu.RLock()
	defer mu.RUnlock()
	c, ok := registry[code]
	if !ok {
		return nil, fmt.Errorf("country %q not registered", code)
	}
	return c, nil
}

// All returns every registered country, sorted by code for stable output.
func All() []Country {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Country, 0, len(registry))
	for _, c := range registry {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code() < out[j].Code() })
	return out
}

// Slab is one marginal tax bracket. UpTo == 0 means the top, unbounded bracket.
type Slab struct {
	UpTo Money // upper bound of this bracket (0 = infinity)
	Rate Money // marginal rate, e.g. 0.20 for 20%
}

// applySlabs computes progressive tax on income across the given brackets,
// returning the total and a per-bracket breakdown. Slabs must be ordered ascending.
func applySlabs(income Money, slabs []Slab) (Money, []SlabCharge) {
	var total Money
	var charges []SlabCharge
	lower := 0.0
	for _, s := range slabs {
		upper := s.UpTo
		if upper == 0 || upper > income {
			upper = income
		}
		if upper <= lower {
			if s.UpTo != 0 {
				lower = s.UpTo
				continue
			}
			break
		}
		band := upper - lower
		amount := band * s.Rate
		total += amount
		charges = append(charges, SlabCharge{
			From:   Round2(lower),
			To:     s.UpTo,
			Rate:   s.Rate,
			Amount: Round2(amount),
		})
		lower = s.UpTo
		if s.UpTo == 0 || income <= s.UpTo {
			break
		}
	}
	return total, charges
}

// exemptDeductions turns declared company allowances into tax deductions,
// capping each at its country-defined annual limit. Allowances are processed in
// declaration order for stable output. Returns the deductions and their total.
func exemptDeductions(declared map[string]Money, allowances []ExemptAllowance) ([]AppliedDeduction, Money) {
	var deductions []AppliedDeduction
	var total Money
	for _, a := range allowances {
		amount := declared[a.ID]
		if amount <= 0 {
			continue
		}
		exempt := min(amount, a.AnnualLimit)
		deductions = append(deductions, AppliedDeduction{
			Name:   a.Name + " (exempt)",
			Amount: Round2(exempt),
		})
		total += exempt
	}
	return deductions, total
}

// Round2 rounds a monetary amount to 2 decimal places.
func Round2(v Money) Money {
	return math.Round(v*100) / 100
}

// nonNeg clamps a value at zero (taxable income / deductions never go negative).
func nonNeg(v Money) Money {
	if v < 0 {
		return 0
	}
	return v
}
