// Command server runs the payroll tax engine: a JSON API plus a static web UI.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"taxengine/internal/api"
	"taxengine/internal/payroll"
	"taxengine/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	webDir := flag.String("web", "web", "directory containing static web UI")
	flag.Parse()

	st := store.New()
	svc := payroll.NewService()
	router := api.NewRouter(st, svc, *webDir)

	srv := &http.Server{
		Addr:         *addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("payroll tax engine listening on %s (web: %s)", *addr, *webDir)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
