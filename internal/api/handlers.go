package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"taxengine/internal/payroll"
	"taxengine/internal/store"
	"taxengine/internal/tax"
)

// Handler holds the dependencies for the HTTP API.
type Handler struct {
	store *store.Store
	svc   *payroll.Service
}

// NewHandler wires the store and payroll service into an API handler.
func NewHandler(s *store.Store, svc *payroll.Service) *Handler {
	return &Handler{store: s, svc: svc}
}

// envelope is the uniform API response shape.
type envelope struct {
	Success bool    `json:"success"`
	Data    any     `json:"data"`
	Error   *string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Success: true, Data: data})
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Success: false, Error: &msg})
}

// employeeView combines the employee record with country context.
type employeeView struct {
	payroll.Employee
	payroll.Profile
}

// Employee handles GET /api/employee.
func (h *Handler) Employee(w http.ResponseWriter, r *http.Request) {
	emp := h.store.Employee()
	profile, err := h.svc.Profile(emp)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, employeeView{Employee: emp, Profile: profile})
}

// Payslip handles GET /api/payslip?month=<1..12>. month is the fiscal-year
// month index (1 = first month of the fiscal year).
func (h *Handler) Payslip(w http.ResponseWriter, r *http.Request) {
	monthStr := r.URL.Query().Get("month")
	if monthStr == "" {
		monthStr = "1"
	}
	month, err := strconv.Atoi(monthStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "month must be an integer 1..12")
		return
	}
	ps, err := h.svc.Payslip(h.store.Employee(), month)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ps)
}

// TaxSummary handles GET /api/tax/summary.
func (h *Handler) TaxSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.TaxSummary(h.store.Employee())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// declareRequest is the POST /api/declarations body.
type declareRequest struct {
	ComponentID string  `json:"componentId"`
	Amount      float64 `json:"amount"`
}

// Declare handles POST /api/declarations and returns the recomputed tax summary.
func (h *Handler) Declare(w http.ResponseWriter, r *http.Request) {
	var req declareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.ComponentID == "" {
		writeErr(w, http.StatusBadRequest, "componentId is required")
		return
	}
	emp, err := h.store.Declare(req.ComponentID, req.Amount)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	summary, err := h.svc.TaxSummary(emp)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// allowanceRequest is the POST /api/company-allowances body.
type allowanceRequest struct {
	ComponentID   string  `json:"componentId"`
	MonthlyAmount float64 `json:"monthlyAmount"`
}

// CompanyAllowance handles POST /api/company-allowances and returns the
// recomputed tax summary.
func (h *Handler) CompanyAllowance(w http.ResponseWriter, r *http.Request) {
	var req allowanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.ComponentID == "" {
		writeErr(w, http.StatusBadRequest, "componentId is required")
		return
	}
	emp, err := h.store.DeclareCompanyAllowance(req.ComponentID, req.MonthlyAmount)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	summary, err := h.svc.TaxSummary(emp)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// Year handles GET /api/year.
func (h *Handler) Year(w http.ResponseWriter, r *http.Request) {
	year, err := h.svc.YearSummary(h.store.Employee())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, year)
}

// countryView is the public shape for a registered country.
type countryView struct {
	Code             string                `json:"code"`
	Name             string                `json:"name"`
	Currency         string                `json:"currency"`
	FiscalYearStart  string                `json:"fiscalYearStart"`
	SavingComponents []tax.SavingComponent `json:"savingComponents"`
}

// Countries handles GET /api/countries (extensibility demo).
func (h *Handler) Countries(w http.ResponseWriter, r *http.Request) {
	var views []countryView
	for _, c := range tax.All() {
		views = append(views, countryView{
			Code:             c.Code(),
			Name:             c.Name(),
			Currency:         c.Currency(),
			FiscalYearStart:  time.Month(c.FiscalYearStartMonth()).String(),
			SavingComponents: c.SavingComponents(),
		})
	}
	writeJSON(w, http.StatusOK, views)
}
