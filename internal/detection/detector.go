package detection

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/timholm/trace-guardian/internal/embedding"
	"github.com/timholm/trace-guardian/internal/index"
	"github.com/timholm/trace-guardian/internal/trace"
)

// Detector is the main entry point for step-wise anomaly detection.
// It maintains a reference to the shared encoder and vector store.
type Detector struct {
	encoder *embedding.Encoder
	store   *index.VectorStore
	cfg     ScoreConfig
	minHistory int
}

// NewDetector creates a Detector.
func NewDetector(enc *embedding.Encoder, store *index.VectorStore, cfg ScoreConfig, minHistory int) *Detector {
	return &Detector{
		encoder:    enc,
		store:      store,
		cfg:        cfg,
		minHistory: minHistory,
	}
}

// Ingest adds all steps of a trace to the vector store (warm-up mode).
// Use this for initial baseline building — it does not run detection.
func (d *Detector) Ingest(t *trace.Trace) {
	for i := range t.Steps {
		s := &t.Steps[i]
		text := trace.StepText(s)
		d.encoder.Fit(text)
		vec := d.encoder.EncodeStep(s)
		entry := &index.Entry{
			ID:        uuid.NewString(),
			TraceID:   t.ID,
			StepID:    s.ID,
			StepType:  string(s.Type),
			Vector:    vec,
			IsAnomaly: s.Error != "",
			CreatedAt: s.Timestamp,
		}
		d.store.Add(entry)
	}
}

// Analyze runs step-wise anomaly detection on a trace and returns a full AnalysisResult.
// Steps from this trace are also added to the vector store after analysis.
func (d *Detector) Analyze(t *trace.Trace) *trace.AnalysisResult {
	result := &trace.AnalysisResult{
		TraceID:    t.ID,
		AnalyzedAt: time.Now(),
	}

	// If not enough history, fall back to error-flag-only detection.
	hasBaseline := d.store.NormalCount() >= d.minHistory

	contents := make([]string, len(t.Steps))
	for i := range t.Steps {
		contents[i] = t.Steps[i].Content
	}
	loopCount := LoopDetect(contents)

	stepScores := make([]float64, 0, len(t.Steps))

	for i := range t.Steps {
		s := &t.Steps[i]
		text := trace.StepText(s)
		d.encoder.Fit(text)
		vec := d.encoder.EncodeStep(s)

		var score float64
		var reason string

		if hasBaseline {
			neighbours := d.store.KNNByType(vec, string(s.Type), d.cfg.KNeighbors, true)
			if len(neighbours) == 0 {
				// Fall back to full-store search when no same-type neighbours.
				neighbours = d.store.KNN(vec, d.cfg.KNeighbors, true)
			}
			distances := make([]float64, len(neighbours))
			for i, r := range neighbours {
				distances[i] = r.Distance
			}
			score = KNNScore(distances, d.cfg.Threshold)
			if score >= 0.5 {
				reason = fmt.Sprintf("high distance from %d normal neighbours (mean=%.3f, threshold=%.3f)",
					len(distances), meanFloat(distances), d.cfg.Threshold)
			}
		}

		// Always flag steps with explicit errors.
		score = ErrorAdjust(score, s.Error != "", d.cfg.ErrorWeight)
		if s.Error != "" {
			reason = fmt.Sprintf("step error: %s", s.Error)
			if score < 0.5 {
				score = 0.5 // minimum score for error steps
			}
		}

		// Add loop penalty to the relevant step.
		if loopCount > 0 && i > 0 && contents[i] == contents[i-1] {
			score = min1(score+d.cfg.LoopPenalty, 1.0)
			reason = "repeated content (potential reasoning loop)"
		}

		stepScores = append(stepScores, score)

		if score >= 0.5 {
			result.Anomalies = append(result.Anomalies, trace.Anomaly{
				StepID:   s.ID,
				StepType: s.Type,
				Score:    score,
				Reason:   reason,
			})
		}

		// Add step to the vector store for future comparisons.
		entry := &index.Entry{
			ID:        uuid.NewString(),
			TraceID:   t.ID,
			StepID:    s.ID,
			StepType:  string(s.Type),
			Vector:    vec,
			IsAnomaly: score >= 0.5,
			CreatedAt: s.Timestamp,
		}
		d.store.Add(entry)
	}

	if len(stepScores) > 0 {
		result.OverallScore = OverallTraceScore(stepScores)
	}

	return result
}

func min1(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
