package api

import (
	"net/http"

	"taxengine/internal/payroll"
	"taxengine/internal/store"
)

// NewRouter builds the HTTP mux: JSON API under /api and the static web UI at /.
func NewRouter(s *store.Store, svc *payroll.Service, webDir string) http.Handler {
	h := NewHandler(s, svc)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/employee", h.Employee)
	mux.HandleFunc("GET /api/payslip", h.Payslip)
	mux.HandleFunc("GET /api/tax/summary", h.TaxSummary)
	mux.HandleFunc("POST /api/declarations", h.Declare)
	mux.HandleFunc("POST /api/company-allowances", h.CompanyAllowance)
	mux.HandleFunc("GET /api/year", h.Year)
	mux.HandleFunc("GET /api/countries", h.Countries)

	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux
}
