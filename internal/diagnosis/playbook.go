package diagnosis

// Playbook is a human-readable remediation guide for a specific failure category.
type Playbook struct {
	ID       string
	Category string
	Title    string
	Steps    []string
}

// playbooks is the built-in knowledge base of remediation playbooks.
var playbooks = []Playbook{
	{
		ID:       "pb-loop",
		Category: CategoryLoop,
		Title:    "Break Reasoning Loop",
		Steps: []string{
			"1. Review the repeated steps to identify what the agent is stuck on.",
			"2. Add an explicit loop-detection guard: count repeated tool calls and break after N attempts.",
			"3. Inject a 'step back and re-plan' prompt when the same action is taken > 2 times.",
			"4. Add a maximum step limit (e.g. 20) to the agent configuration.",
			"5. Log the loop trigger to PagerDuty / alerting channel for human review.",
		},
	},
	{
		ID:       "pb-hallucination",
		Category: CategoryHallucination,
		Title:    "Mitigate Hallucination",
		Steps: []string{
			"1. Enable fact-checking by adding a verification step after each Generate step.",
			"2. Increase retrieval context: fetch more documents to ground the response.",
			"3. Lower LLM temperature (e.g. 0.2) for factual tasks.",
			"4. Add a self-consistency check: generate multiple responses and cross-validate.",
			"5. Route flagged outputs to a human reviewer before downstream use.",
		},
	},
	{
		ID:       "pb-coord-failure",
		Category: CategoryCoordinationFailure,
		Title:    "Fix Agent Coordination Failure",
		Steps: []string{
			"1. Check that the delegating agent is passing the correct input schema to the subagent.",
			"2. Add explicit handoff validation: subagent should acknowledge receipt and confirm understanding.",
			"3. Implement a retry policy for failed delegations (exponential backoff, max 3 retries).",
			"4. Add shared memory / scratchpad that all agents can read to stay in sync.",
			"5. Review agent roles and responsibilities for overlap or gaps.",
		},
	},
	{
		ID:       "pb-tool-failure",
		Category: CategoryToolFailure,
		Title:    "Recover from Tool Failure",
		Steps: []string{
			"1. Add error handling around tool calls; log the full error response.",
			"2. Implement fallback tools or alternative strategies when primary tool fails.",
			"3. Add input validation before invoking tools to catch malformed inputs early.",
			"4. Set timeouts on external tool calls (default: 30s).",
			"5. Alert on repeated tool failures — may indicate infrastructure issues.",
		},
	},
	{
		ID:       "pb-context-overflow",
		Category: CategoryContextOverflow,
		Title:    "Handle Context Window Overflow",
		Steps: []string{
			"1. Enable dynamic context truncation: summarise older steps before adding new ones.",
			"2. Move long-term facts to an external retrieval store (RAG).",
			"3. Split long tasks into shorter sub-tasks with dedicated context windows.",
			"4. Monitor token usage per step and alert at 80% of model context limit.",
		},
	},
	{
		ID:       "pb-slow-response",
		Category: CategorySlowResponse,
		Title:    "Diagnose Slow Agent Response",
		Steps: []string{
			"1. Identify the slowest steps from the trace duration metrics.",
			"2. For LLM calls: check if the model is overloaded; consider switching to a faster model.",
			"3. For tool calls: add caching for repeated identical queries.",
			"4. Enable streaming responses to reduce perceived latency.",
			"5. Set per-step SLOs and alert when exceeded.",
		},
	},
	{
		ID:       "pb-unknown",
		Category: CategoryUnknown,
		Title:    "General Trace Debugging",
		Steps: []string{
			"1. Review all anomalous steps in the trace dashboard.",
			"2. Compare with similar healthy traces to identify the divergence point.",
			"3. Enable verbose logging in your agent framework for the next run.",
			"4. File a bug with the full trace ID attached for your team's review.",
		},
	},
}

// PlaybookForCategory returns the playbook for a given category, or the generic
// fallback if none is found.
func PlaybookForCategory(category string) *Playbook {
	for i := range playbooks {
		if playbooks[i].Category == category {
			return &playbooks[i]
		}
	}
	// Return unknown playbook.
	for i := range playbooks {
		if playbooks[i].Category == CategoryUnknown {
			return &playbooks[i]
		}
	}
	return nil
}

// AllPlaybooks returns all built-in playbooks.
func AllPlaybooks() []Playbook {
	return playbooks
}
