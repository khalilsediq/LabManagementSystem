package http

import (
	"context"
	"log"
	"net/http"
	"time"
)

// HealthFunc reports backend liveness (typically a database ping). nil means the
// server reports healthy without checking dependencies.
type HealthFunc func(ctx context.Context) error

// Deps are the collaborators a Server needs. They are interfaces so the
// transport layer is decoupled from the concrete service implementations.
//
// Fields are added as features land; main.go injects the concrete services.
type Deps struct {
	CORSOrigin string
	Health     HealthFunc

	Patients patientService
	Tests    testService
	Panels   panelService
	Orders   orderService
	Results  resultService
	Reports  reportService
}

// Server holds the router and its dependencies.
type Server struct {
	mux  *http.ServeMux
	deps Deps
}

// NewServer builds a Server and registers all routes.
func NewServer(d Deps) *Server {
	s := &Server{mux: http.NewServeMux(), deps: d}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)

	// Patients
	s.mux.HandleFunc("GET /api/patients", s.handleListPatients)
	s.mux.HandleFunc("POST /api/patients", s.handleCreatePatient)
	s.mux.HandleFunc("GET /api/patients/{id}", s.handleGetPatient)
	s.mux.HandleFunc("PUT /api/patients/{id}", s.handleUpdatePatient)

	s.registerCatalogRoutes() // tests, panels, reference ranges
	s.registerOrderRoutes()   // orders/transactions, results, reports
}

// Handler returns the fully wrapped http.Handler (router + middleware).
func (s *Server) Handler() http.Handler {
	return s.recoverMW(s.logMW(s.corsMW(s.mux)))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if s.deps.Health != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.deps.Health(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "degraded", "database": "down"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "database": "up", "time": time.Now().UTC()})
}

// --- middleware ---

func (s *Server) corsMW(next http.Handler) http.Handler {
	origin := s.deps.CORSOrigin
	if origin == "" {
		origin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (s *Server) logMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

// headerTracker records whether anything has been written to the response so the
// panic handler does not attempt to set a 500 status after the header/body has
// already been (partially) sent — which would be a no-op and log a spurious
// "superfluous WriteHeader" warning.
type headerTracker struct {
	http.ResponseWriter
	wrote bool
}

func (h *headerTracker) WriteHeader(code int) {
	h.wrote = true
	h.ResponseWriter.WriteHeader(code)
}

func (h *headerTracker) Write(b []byte) (int, error) {
	h.wrote = true
	return h.ResponseWriter.Write(b)
}

func (s *Server) recoverMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ht := &headerTracker{ResponseWriter: w}
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				if !ht.wrote {
					writeJSON(ht, http.StatusInternalServerError, errorBody{Error: "internal server error"})
				}
			}
		}()
		next.ServeHTTP(ht, r)
	})
}
