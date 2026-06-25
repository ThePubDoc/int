package store

import (
	"fmt"
	"sync"

	"taxengine/internal/payroll"
	"taxengine/internal/tax"
)

// Store is an in-memory, concurrency-safe holder for the demo employee.
// Reads and writes return copies so callers cannot mutate internal state.
type Store struct {
	mu  sync.RWMutex
	emp payroll.Employee
}

// New creates a store seeded with a demo India-based employee.
func New() *Store {
	return &Store{emp: seedEmployee()}
}

// Employee returns a deep-ish copy of the current employee.
func (s *Store) Employee() payroll.Employee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneEmployee(s.emp)
}

// Declare records (or clears) a government tax-saving declaration after
// validating the component is offered by the employee's country.
func (s *Store) Declare(componentID string, amount float64) (payroll.Employee, error) {
	if amount < 0 {
		return payroll.Employee{}, fmt.Errorf("declared amount must be non-negative")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	country, err := tax.Get(s.emp.CountryCode)
	if err != nil {
		return payroll.Employee{}, err
	}
	if !validComponent(country, componentID) {
		return payroll.Employee{}, fmt.Errorf("component %q is not a saving component for %s", componentID, country.Name())
	}

	if s.emp.Declarations == nil {
		s.emp.Declarations = map[string]float64{}
	}
	if amount == 0 {
		delete(s.emp.Declarations, componentID)
	} else {
		s.emp.Declarations[componentID] = amount
	}
	return cloneEmployee(s.emp), nil
}

// DeclareCompanyAllowance records (or clears) a company-provided allowance
// after validating it is offered by the employee's country. The amount is the
// monthly value of the allowance.
func (s *Store) DeclareCompanyAllowance(componentID string, monthlyAmount float64) (payroll.Employee, error) {
	if monthlyAmount < 0 {
		return payroll.Employee{}, fmt.Errorf("allowance amount must be non-negative")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	country, err := tax.Get(s.emp.CountryCode)
	if err != nil {
		return payroll.Employee{}, err
	}
	if !validAllowance(country, componentID) {
		return payroll.Employee{}, fmt.Errorf("component %q is not a company allowance for %s", componentID, country.Name())
	}

	if s.emp.CompanyAllowances == nil {
		s.emp.CompanyAllowances = map[string]float64{}
	}
	if monthlyAmount == 0 {
		delete(s.emp.CompanyAllowances, componentID)
	} else {
		s.emp.CompanyAllowances[componentID] = monthlyAmount
	}
	return cloneEmployee(s.emp), nil
}

func validComponent(country tax.Country, componentID string) bool {
	for _, c := range country.SavingComponents() {
		if c.ID == componentID {
			return true
		}
	}
	return false
}

func validAllowance(country tax.Country, componentID string) bool {
	for _, a := range country.CompanyAllowances() {
		if a.ID == componentID {
			return true
		}
	}
	return false
}

func cloneEmployee(e payroll.Employee) payroll.Employee {
	out := e
	out.Components = append([]payroll.SalaryComponent(nil), e.Components...)
	out.Declarations = make(map[string]float64, len(e.Declarations))
	for k, v := range e.Declarations {
		out.Declarations[k] = v
	}
	out.CompanyAllowances = make(map[string]float64, len(e.CompanyAllowances))
	for k, v := range e.CompanyAllowances {
		out.CompanyAllowances[k] = v
	}
	return out
}

// seedEmployee builds a representative India-based salaried employee with a
// ₹12,00,000 annual package.
func seedEmployee() payroll.Employee {
	return payroll.Employee{
		ID:              "emp-001",
		Name:            "Aarav Sharma",
		CountryCode:     "IN",
		FiscalStartYear: 2026,
		Components: []payroll.SalaryComponent{
			{Name: "Basic Salary", Kind: payroll.Earning, Monthly: 50_000, Taxable: true},
			{Name: "House Rent Allowance", Kind: payroll.Earning, Monthly: 20_000, Taxable: true},
			{Name: "Special Allowance", Kind: payroll.Earning, Monthly: 25_000, Taxable: true},
			{Name: "Meal & Travel Allowance", Kind: payroll.Earning, Monthly: 5_000, Taxable: true},
			{Name: "Provident Fund", Kind: payroll.Deduction, Monthly: 6_000},
			{Name: "Professional Tax", Kind: payroll.Deduction, Monthly: 200},
		},
		Declarations:      map[string]float64{},
		CompanyAllowances: map[string]float64{},
	}
}
