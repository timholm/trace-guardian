package trace

import (
	"time"
)

// Framework identifies the multi-agent framework that produced a trace.
type Framework string

const (
	FrameworkLangChain Framework = "langchain"
	FrameworkDify      Framework = "dify"
	FrameworkCrewAI    Framework = "crewai"
	FrameworkCustom    Framework = "custom"
	FrameworkOTel      Framework = "opentelemetry"
)

// StepType categorizes a reasoning step.
type StepType string

const (
	StepTypeThink    StepType = "think"
	StepTypeAct      StepType = "act"
	StepTypeObserve  StepType = "observe"
	StepTypePlan     StepType = "plan"
	StepTypeReflect  StepType = "reflect"
	StepTypeDelegate StepType = "delegate"
	StepTypeRetrieve StepType = "retrieve"
	StepTypeGenerate StepType = "generate"
	StepTypeUnknown  StepType = "unknown"
)

// Step represents one discrete reasoning action in a trace.
type Step struct {
	ID        string            `json:"id"`
	Type      StepType          `json:"type"`
	AgentID   string            `json:"agent_id"`
	Content   string            `json:"content"`
	Input     string            `json:"input,omitempty"`
	Output    string            `json:"output,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	DurationMs int64            `json:"duration_ms,omitempty"`
	Error     string            `json:"error,omitempty"`
	TokensIn  int               `json:"tokens_in,omitempty"`
	TokensOut int               `json:"tokens_out,omitempty"`
}

// Trace is a complete execution record of an agent run.
type Trace struct {
	ID        string            `json:"id"`
	AgentID   string            `json:"agent_id"`
	SessionID string            `json:"session_id,omitempty"`
	Framework Framework         `json:"framework"`
	Steps     []Step            `json:"steps"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	StartTime time.Time         `json:"start_time"`
	EndTime   time.Time         `json:"end_time,omitempty"`
	// Tags allows arbitrary labelling (e.g. "env:prod", "team:payments").
	Tags []string `json:"tags,omitempty"`
}

// Duration returns the wall-clock duration of the trace.
func (t *Trace) Duration() time.Duration {
	if t.EndTime.IsZero() {
		return 0
	}
	return t.EndTime.Sub(t.StartTime)
}

// HasError returns true if any step contains an error.
func (t *Trace) HasError() bool {
	for _, s := range t.Steps {
		if s.Error != "" {
			return true
		}
	}
	return false
}

// TotalTokens sums tokens across all steps.
func (t *Trace) TotalTokens() (in, out int) {
	for _, s := range t.Steps {
		in += s.TokensIn
		out += s.TokensOut
	}
	return
}

// AnalysisResult is the output of the detection + diagnosis pipeline for a trace.
type AnalysisResult struct {
	TraceID    string       `json:"trace_id"`
	Anomalies  []Anomaly    `json:"anomalies"`
	RootCauses []RootCause  `json:"root_causes,omitempty"`
	Playbooks  []string     `json:"playbooks,omitempty"`
	OverallScore float64    `json:"overall_score"` // 0=normal, 1=certain failure
	AnalyzedAt time.Time    `json:"analyzed_at"`
}

// Anomaly describes an anomalous step.
type Anomaly struct {
	StepID   string  `json:"step_id"`
	StepType StepType `json:"step_type"`
	Score    float64 `json:"score"` // 0..1, higher = more anomalous
	Reason   string  `json:"reason"`
}

// RootCause describes why the trace failed.
type RootCause struct {
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Evidence    []string `json:"evidence,omitempty"`
	Confidence  float64  `json:"confidence"` // 0..1
}
