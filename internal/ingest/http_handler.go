package ingest

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/timholm/trace-guardian/internal/trace"
)

// Handler exposes an HTTP endpoint for trace ingestion.
// POST /ingest        — single JSON trace
// POST /ingest/otel   — OpenTelemetry spans payload
// POST /ingest/batch  — newline-delimited JSON traces
type Handler struct {
	onTrace func(*trace.Trace) (*trace.AnalysisResult, error)
}

// NewHandler creates an ingest Handler. onTrace is called for every successfully
// parsed trace; it should run detection and store the result.
func NewHandler(onTrace func(*trace.Trace) (*trace.AnalysisResult, error)) *Handler {
	return &Handler{onTrace: onTrace}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ingest", h.handleSingle)
	mux.HandleFunc("/ingest/otel", h.handleOTel)
	mux.HandleFunc("/ingest/batch", h.handleBatch)
}

func (h *Handler) handleSingle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}
	t, err := trace.ParseJSON(body)
	if err != nil {
		http.Error(w, "parse error: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := h.onTrace(t)
	if err != nil {
		http.Error(w, "analysis error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) handleOTel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}
	t, err := trace.FromOTelSpans(body)
	if err != nil {
		http.Error(w, "parse error: "+err.Error(), http.StatusBadRequest)
		return
	}
	result, err := h.onTrace(t)
	if err != nil {
		http.Error(w, "analysis error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	traces, err := trace.ParseJSONStream(io.LimitReader(r.Body, 50<<20))
	if err != nil {
		http.Error(w, "parse error: "+err.Error(), http.StatusBadRequest)
		return
	}
	results := make([]*trace.AnalysisResult, 0, len(traces))
	for _, t := range traces {
		result, err := h.onTrace(t)
		if err != nil {
			http.Error(w, "analysis error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		results = append(results, result)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
