package trace

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ParseJSON parses a Trace from raw JSON bytes.
func ParseJSON(data []byte) (*Trace, error) {
	var t Trace
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("trace parse: %w", err)
	}
	return Validate(&t)
}

// ParseJSONStream reads multiple newline-delimited JSON traces from r.
func ParseJSONStream(r io.Reader) ([]*Trace, error) {
	dec := json.NewDecoder(r)
	var out []*Trace
	for {
		var t Trace
		if err := dec.Decode(&t); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("stream parse: %w", err)
		}
		validated, err := Validate(&t)
		if err != nil {
			return nil, err
		}
		out = append(out, validated)
	}
	return out, nil
}

// Validate fills in missing fields and checks required ones.
func Validate(t *Trace) (*Trace, error) {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.AgentID == "" {
		t.AgentID = "unknown"
	}
	if t.Framework == "" {
		t.Framework = FrameworkCustom
	}
	if t.StartTime.IsZero() {
		t.StartTime = time.Now()
	}
	for i := range t.Steps {
		s := &t.Steps[i]
		if s.ID == "" {
			s.ID = uuid.NewString()
		}
		if s.Type == "" {
			s.Type = StepTypeUnknown
		}
		if s.Timestamp.IsZero() {
			s.Timestamp = t.StartTime
		}
		if s.AgentID == "" {
			s.AgentID = t.AgentID
		}
	}
	return t, nil
}

// FromOTelSpans converts a simplified OpenTelemetry span payload into a Trace.
// Expected format: {"resource_spans":[{"scope_spans":[{"spans":[...]}]}]}
func FromOTelSpans(data []byte) (*Trace, error) {
	var raw struct {
		ResourceSpans []struct {
			Resource struct {
				Attributes []otelAttr `json:"attributes"`
			} `json:"resource"`
			ScopeSpans []struct {
				Spans []otelSpan `json:"spans"`
			} `json:"scope_spans"`
		} `json:"resource_spans"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("otel parse: %w", err)
	}

	t := &Trace{
		ID:        uuid.NewString(),
		Framework: FrameworkOTel,
		StartTime: time.Now(),
		Metadata:  map[string]string{},
	}

	for _, rs := range raw.ResourceSpans {
		for _, attr := range rs.Resource.Attributes {
			t.Metadata[attr.Key] = fmt.Sprint(attr.Value.StringValue)
			if attr.Key == "agent.id" {
				t.AgentID = attr.Value.StringValue
			}
		}
		for _, ss := range rs.ScopeSpans {
			for _, span := range ss.Spans {
				step := otelSpanToStep(span)
				t.Steps = append(t.Steps, step)
			}
		}
	}

	if len(t.Steps) > 0 {
		t.StartTime = t.Steps[0].Timestamp
		t.EndTime = t.Steps[len(t.Steps)-1].Timestamp
	}

	return Validate(t)
}

type otelAttr struct {
	Key   string `json:"key"`
	Value struct {
		StringValue string `json:"stringValue"`
	} `json:"value"`
}

type otelSpan struct {
	TraceID           string     `json:"traceId"`
	SpanID            string     `json:"spanId"`
	Name              string     `json:"name"`
	StartTimeUnixNano string     `json:"startTimeUnixNano"`
	EndTimeUnixNano   string     `json:"endTimeUnixNano"`
	Attributes        []otelAttr `json:"attributes"`
	Status            struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"status"`
}

func otelSpanToStep(span otelSpan) Step {
	step := Step{
		ID:      span.SpanID,
		Content: span.Name,
		Type:    inferStepType(span.Name),
	}
	for _, attr := range span.Attributes {
		switch attr.Key {
		case "agent.id":
			step.AgentID = attr.Value.StringValue
		case "llm.input":
			step.Input = attr.Value.StringValue
		case "llm.output":
			step.Output = attr.Value.StringValue
		case "llm.error":
			step.Error = attr.Value.StringValue
		}
	}
	if span.Status.Code == "STATUS_CODE_ERROR" {
		step.Error = span.Status.Message
	}
	return step
}

func inferStepType(name string) StepType {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "think") || strings.Contains(lower, "reason"):
		return StepTypeThink
	case strings.Contains(lower, "act") || strings.Contains(lower, "tool"):
		return StepTypeAct
	case strings.Contains(lower, "observ"):
		return StepTypeObserve
	case strings.Contains(lower, "plan"):
		return StepTypePlan
	case strings.Contains(lower, "reflect"):
		return StepTypeReflect
	case strings.Contains(lower, "delegate") || strings.Contains(lower, "handoff"):
		return StepTypeDelegate
	case strings.Contains(lower, "retriev") || strings.Contains(lower, "search"):
		return StepTypeRetrieve
	case strings.Contains(lower, "generat") || strings.Contains(lower, "llm") || strings.Contains(lower, "chat"):
		return StepTypeGenerate
	default:
		return StepTypeUnknown
	}
}
