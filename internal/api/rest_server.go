package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/timholm/trace-guardian/internal/diagnosis"
	"github.com/timholm/trace-guardian/internal/ingest"
	"github.com/timholm/trace-guardian/internal/trace"
)

// Server is the REST API server for trace-guardian.
type Server struct {
	addr    string
	handler http.Handler
	srv     *http.Server

	mu      sync.RWMutex
	results map[string]*trace.AnalysisResult // keyed by trace ID
	matcher *diagnosis.Matcher
}

// NewServer creates an API server.
// onTrace is the ingestion callback (detection + diagnosis pipeline).
func NewServer(addr string, onTrace func(*trace.Trace) (*trace.AnalysisResult, error), matcher *diagnosis.Matcher) *Server {
	s := &Server{
		addr:    addr,
		results: make(map[string]*trace.AnalysisResult),
		matcher: matcher,
	}

	mux := http.NewServeMux()

	// Ingest endpoints.
	ingestHandler := ingest.NewHandler(func(t *trace.Trace) (*trace.AnalysisResult, error) {
		result, err := onTrace(t)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.results[t.ID] = result
		s.mu.Unlock()
		return result, nil
	})
	ingestHandler.RegisterRoutes(mux)

	// Query endpoints.
	mux.HandleFunc("/results/", s.handleGetResult)
	mux.HandleFunc("/playbooks", s.handlePlaybooks)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/stats", s.handleStats)

	s.handler = mux
	s.srv = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	return s
}

// Start starts the HTTP server (blocking).
func (s *Server) Start() error {
	fmt.Printf("trace-guardian REST API listening on %s\n", s.addr)
	return s.srv.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}

// Handler returns the underlying http.Handler (for testing).
func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) handleGetResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Path[len("/results/"):]
	if id == "" {
		// List all results.
		s.mu.RLock()
		list := make([]*trace.AnalysisResult, 0, len(s.results))
		for _, v := range s.results {
			list = append(list, v)
		}
		s.mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
		return
	}
	s.mu.RLock()
	result, ok := s.results[id]
	s.mu.RUnlock()
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handlePlaybooks(w http.ResponseWriter, r *http.Request) {
	pb := diagnosis.AllPlaybooks()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pb)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	total := len(s.results)
	anomalous := 0
	for _, v := range s.results {
		if v.OverallScore >= 0.5 {
			anomalous++
		}
	}
	s.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_traces":     total,
		"anomalous_traces": anomalous,
	})
}
