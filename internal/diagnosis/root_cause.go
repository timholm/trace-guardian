package diagnosis

import (
	"strings"

	"github.com/timholm/trace-guardian/internal/trace"
)

// Failure categories.
const (
	CategoryLoop               = "reasoning_loop"
	CategoryHallucination      = "hallucination"
	CategoryCoordinationFailure = "coordination_failure"
	CategoryToolFailure        = "tool_failure"
	CategoryContextOverflow    = "context_overflow"
	CategorySlowResponse       = "slow_response"
	CategoryUnknown            = "unknown"
)

// Matcher analyses an AnalysisResult and returns a list of root causes.
type Matcher struct{}

func NewMatcher() *Matcher {
	return &Matcher{}
}

// Diagnose returns root causes and associated playbook IDs for a trace.
func (m *Matcher) Diagnose(t *trace.Trace, result *trace.AnalysisResult) ([]trace.RootCause, []string) {
	var causes []trace.RootCause
	playbooks := make(map[string]bool)

	// --- Check for reasoning loops ---
	if lc := countLoops(t); lc > 0 {
		causes = append(causes, trace.RootCause{
			Category:    CategoryLoop,
			Description: "Agent repeated the same step content multiple times",
			Evidence:    loopEvidence(t),
			Confidence:  clamp(float64(lc)*0.3, 0, 1),
		})
		playbooks["pb-loop"] = true
	}

	// --- Check for tool failures ---
	if errSteps := errorSteps(t); len(errSteps) > 0 {
		toolErrors := filterByType(errSteps, trace.StepTypeAct, trace.StepTypeRetrieve)
		if len(toolErrors) > 0 {
			causes = append(causes, trace.RootCause{
				Category:    CategoryToolFailure,
				Description: "One or more tool invocations returned errors",
				Evidence:    stepErrors(toolErrors),
				Confidence:  clamp(float64(len(toolErrors))*0.5, 0, 1),
			})
			playbooks["pb-tool-failure"] = true
		}
	}

	// --- Check for coordination failures (delegate steps with errors) ---
	delegateErrors := filterByType(errorSteps(t), trace.StepTypeDelegate)
	if len(delegateErrors) > 0 {
		causes = append(causes, trace.RootCause{
			Category:    CategoryCoordinationFailure,
			Description: "Agent delegation or handoff failed",
			Evidence:    stepErrors(delegateErrors),
			Confidence:  clamp(float64(len(delegateErrors))*0.6, 0, 1),
		})
		playbooks["pb-coord-failure"] = true
	}

	// --- Check for context overflow (based on token counts or error messages) ---
	if hasContextOverflow(t) {
		causes = append(causes, trace.RootCause{
			Category:    CategoryContextOverflow,
			Description: "Trace shows signs of context window overflow",
			Evidence:    contextOverflowEvidence(t),
			Confidence:  0.8,
		})
		playbooks["pb-context-overflow"] = true
	}

	// --- Check for slow response (based on anomaly scores on Generate steps) ---
	slowSteps := slowGenerateSteps(t, result)
	if len(slowSteps) > 0 {
		causes = append(causes, trace.RootCause{
			Category:    CategorySlowResponse,
			Description: "One or more generation steps exceeded expected duration",
			Evidence:    slowSteps,
			Confidence:  0.6,
		})
		playbooks["pb-slow-response"] = true
	}

	// --- Fallback: anomaly without clear category ---
	if len(causes) == 0 && result.OverallScore >= 0.5 {
		causes = append(causes, trace.RootCause{
			Category:    CategoryUnknown,
			Description: "Anomalous trace without a specific matched failure pattern",
			Confidence:  result.OverallScore,
		})
		playbooks["pb-unknown"] = true
	}

	pbList := make([]string, 0, len(playbooks))
	for pb := range playbooks {
		pbList = append(pbList, pb)
	}
	return causes, pbList
}

// --- helpers ---

func countLoops(t *trace.Trace) int {
	if len(t.Steps) < 2 {
		return 0
	}
	count := 0
	for i := 1; i < len(t.Steps); i++ {
		if t.Steps[i].Content == t.Steps[i-1].Content {
			count++
		}
	}
	return count
}

func loopEvidence(t *trace.Trace) []string {
	var ev []string
	for i := 1; i < len(t.Steps); i++ {
		if t.Steps[i].Content == t.Steps[i-1].Content {
			ev = append(ev, "step "+t.Steps[i].ID+" repeats content of step "+t.Steps[i-1].ID)
		}
	}
	return ev
}

func errorSteps(t *trace.Trace) []*trace.Step {
	var out []*trace.Step
	for i := range t.Steps {
		if t.Steps[i].Error != "" {
			out = append(out, &t.Steps[i])
		}
	}
	return out
}

func filterByType(steps []*trace.Step, types ...trace.StepType) []*trace.Step {
	typeSet := make(map[trace.StepType]bool)
	for _, tp := range types {
		typeSet[tp] = true
	}
	var out []*trace.Step
	for _, s := range steps {
		if typeSet[s.Type] {
			out = append(out, s)
		}
	}
	return out
}

func stepErrors(steps []*trace.Step) []string {
	out := make([]string, 0, len(steps))
	for _, s := range steps {
		out = append(out, "step "+s.ID+" ("+string(s.Type)+"): "+s.Error)
	}
	return out
}

func hasContextOverflow(t *trace.Trace) bool {
	for _, s := range t.Steps {
		if strings.Contains(strings.ToLower(s.Error), "context") &&
			(strings.Contains(strings.ToLower(s.Error), "length") ||
				strings.Contains(strings.ToLower(s.Error), "limit") ||
				strings.Contains(strings.ToLower(s.Error), "overflow") ||
				strings.Contains(strings.ToLower(s.Error), "too long")) {
			return true
		}
		if strings.Contains(strings.ToLower(s.Content), "context length exceeded") {
			return true
		}
	}
	return false
}

func contextOverflowEvidence(t *trace.Trace) []string {
	var ev []string
	for _, s := range t.Steps {
		lower := strings.ToLower(s.Error + " " + s.Content)
		if strings.Contains(lower, "context") {
			ev = append(ev, "step "+s.ID+": "+s.Error)
		}
	}
	return ev
}

func slowGenerateSteps(t *trace.Trace, result *trace.AnalysisResult) []string {
	// Flag Generate steps with duration > 30s.
	const slowThresholdMs = 30_000
	var ev []string
	for _, s := range t.Steps {
		if s.Type == trace.StepTypeGenerate && s.DurationMs > slowThresholdMs {
			ev = append(ev, "step "+s.ID+" took "+msToHuman(s.DurationMs))
		}
	}
	return ev
}

func msToHuman(ms int64) string {
	if ms < 1000 {
		return "< 1s"
	}
	return strings.TrimRight(strings.TrimRight(
		string(rune('0'+ms/1000))+"s", "0"), ".") // simple
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
