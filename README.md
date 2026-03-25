# trace-guardian

Real-time failure detection and diagnosis for LLM multi-agent systems.

## What it does

trace-guardian ingests reasoning traces from multi-agent frameworks (LangChain, Dify, CrewAI, custom) via HTTP API and builds contrastive embeddings of agent reasoning patterns using TF-IDF with random projection (Johnson-Lindenstrauss). Each incoming trace is scored step-by-step against a kNN baseline of normal traces, anomalous steps are flagged, and the system automatically diagnoses root causes (reasoning loops, tool failures, coordination failures, context overflow, slow responses) and returns a remediation playbook. Based on the technique described in [arxiv:2603.21522](https://arxiv.org/abs/2603.21522).

## Install

```
go install github.com/timholm/trace-guardian@latest
```

Or build from source:

```
git clone https://github.com/timholm/trace-guardian.git
cd trace-guardian
make build
```

## Usage

**Start the daemon (defaults: HTTP on :8080):**

```
./trace-guardian serve
```

```
trace-guardian REST API listening on :8080
```

**Start with a custom config file:**

```
./trace-guardian serve --config ./my-config.json
```

**Ingest a trace and receive an analysis result:**

```
curl -X POST http://localhost:8080/ingest \
  -H 'Content-Type: application/json' \
  -d '{
    "id": "trace-001",
    "agent_id": "payments-agent",
    "framework": "langchain",
    "start_time": "2026-03-25T10:00:00Z",
    "steps": [
      {"id": "s1", "type": "think", "agent_id": "payments-agent", "content": "I need to look up the account balance", "timestamp": "2026-03-25T10:00:01Z"},
      {"id": "s2", "type": "act",   "agent_id": "payments-agent", "content": "call balance_api", "error": "timeout after 30s", "timestamp": "2026-03-25T10:00:02Z"}
    ]
  }'
```

```json
{
  "trace_id": "trace-001",
  "overall_score": 0.75,
  "anomalies": [
    {"step_id": "s2", "step_type": "act", "score": 0.75, "reason": "step error: timeout after 30s"}
  ],
  "root_causes": [
    {"category": "tool_failure", "description": "One or more tool invocations returned errors", "evidence": ["step s2 (act): timeout after 30s"], "confidence": 0.5}
  ],
  "playbooks": ["pb-tool-failure"],
  "analyzed_at": "2026-03-25T10:00:02Z"
}
```

**Query a previously-analyzed trace:**

```
curl http://localhost:8080/results/trace-001
```

**List all built-in remediation playbooks:**

```
curl http://localhost:8080/playbooks
```

## API

### CLI

```
trace-guardian [--config <path>] <command>

Commands:
  serve    Start the HTTP daemon

Flags:
  --config string   config file path (default: ./trace-guardian.json)
```

### HTTP Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/ingest` | Ingest a single JSON trace; returns `AnalysisResult` |
| `POST` | `/ingest/otel` | Ingest an OpenTelemetry spans payload; returns `AnalysisResult` |
| `POST` | `/ingest/batch` | Ingest newline-delimited JSON traces; returns `[]AnalysisResult` |
| `GET`  | `/results/` | List all analysis results |
| `GET`  | `/results/{traceID}` | Get analysis result for a specific trace |
| `GET`  | `/playbooks` | List all built-in remediation playbooks |
| `GET`  | `/health` | Health check — returns `{"status":"ok","time":"..."}` |
| `GET`  | `/stats` | Returns `{"total_traces": N, "anomalous_traces": M}` |

### Key Types

**Trace** (POST body for `/ingest`):

```json
{
  "id": "string",
  "agent_id": "string",
  "session_id": "string (optional)",
  "framework": "langchain|dify|crewai|custom|opentelemetry",
  "start_time": "RFC3339",
  "end_time": "RFC3339 (optional)",
  "tags": ["string"],
  "steps": [
    {
      "id": "string",
      "type": "think|act|observe|plan|reflect|delegate|retrieve|generate|unknown",
      "agent_id": "string",
      "content": "string",
      "input": "string (optional)",
      "output": "string (optional)",
      "error": "string (optional)",
      "timestamp": "RFC3339",
      "duration_ms": 0,
      "tokens_in": 0,
      "tokens_out": 0
    }
  ]
}
```

**AnalysisResult** (response):

```json
{
  "trace_id": "string",
  "overall_score": 0.0,
  "anomalies": [{"step_id": "string", "step_type": "string", "score": 0.0, "reason": "string"}],
  "root_causes": [{"category": "string", "description": "string", "evidence": ["string"], "confidence": 0.0}],
  "playbooks": ["string"],
  "analyzed_at": "RFC3339"
}
```

### Config File (JSON)

```json
{
  "server": {
    "http_addr": ":8080",
    "grpc_addr": ":9090"
  },
  "storage": {
    "data_dir": "./data",
    "retention_period": 720000000000,
    "max_traces": 100000
  },
  "detection": {
    "anomaly_threshold": 0.35,
    "min_history_size": 20,
    "k_neighbors": 5
  },
  "embedding": {
    "dim": 128,
    "vocab_size": 10000,
    "random_seed": 42
  }
}
```

## Architecture

| Path | Description |
|------|-------------|
| `main.go` | Entry point — delegates to `cmd/traced` |
| `cmd/traced/root.go` | Cobra root command, `--config` flag, `Execute()` |
| `cmd/traced/serve.go` | `serve` subcommand — wires up all components and starts HTTP server |
| `internal/config/config.go` | Config struct, defaults, JSON loading |
| `internal/trace/schema.go` | Core data types: `Trace`, `Step`, `AnalysisResult`, `Anomaly`, `RootCause` |
| `internal/trace/parser.go` | `ParseJSON`, `ParseJSONStream`, `FromOTelSpans`, `Tokenize`, `StepText` |
| `internal/trace/normalizer.go` | Trace normalization (dedup, ordering, field sanitization) |
| `internal/embedding/encoder.go` | TF-IDF + random projection encoder; `Fit`, `Encode`, `EncodeStep` |
| `internal/embedding/contrastive.go` | Contrastive loss helpers for distinguishing normal vs anomalous embeddings |
| `internal/index/vector_store.go` | In-memory flat vector index; `Add`, `KNN`, `KNNByType`, `NormalCount` |
| `internal/detection/anomaly_score.go` | `KNNScore`, `ErrorAdjust`, `LoopDetect`, `OverallTraceScore` |
| `internal/detection/detector.go` | `Detector` — orchestrates encoding, kNN lookup, and step scoring |
| `internal/diagnosis/root_cause.go` | `Matcher.Diagnose` — maps anomalies to failure categories |
| `internal/diagnosis/playbook.go` | Built-in remediation playbooks; `PlaybookForCategory`, `AllPlaybooks` |
| `internal/ingest/http_handler.go` | HTTP ingest handler for `/ingest`, `/ingest/otel`, `/ingest/batch` |
| `internal/api/rest_server.go` | REST API server — routes, result cache, stats |

## References

### Research Papers

- [arxiv:2603.21522](https://arxiv.org/abs/2603.21522) — The core technique underlying trace-guardian's contrastive embedding approach for reasoning-level failure detection in multi-agent LLM systems.

### Related Projects

- [langchain-ai/langchain](https://github.com/langchain-ai/langchain) — Primary framework whose trace format is supported; informed the step-type taxonomy and tool-call failure patterns.
- [langgenius/dify](https://github.com/langgenius/dify) — Second supported framework; informed OTel-compatible span ingestion design.
- [ollama/ollama](https://github.com/ollama/ollama) — Reference for single-binary Go daemon architecture and embedded storage patterns.
- [open-webui/open-webui](https://github.com/open-webui/open-webui) — Reference for agent session/trace UI conventions.
- [huggingface/transformers](https://github.com/huggingface/transformers) — Informed the tokenization and embedding vocabulary design.
- [f/prompts.chat](https://github.com/f/prompts.chat) — Reference for prompt pattern taxonomy used in playbook categories.
- [affaan-m/everything-claude-code](https://github.com/affaan-m/everything-claude-code) — Reference implementation patterns.

### Market Analysis

The buyer is platform engineering teams at companies running multi-agent LLM systems in production (fintech, healthcare, enterprise automation) who currently have zero visibility into reasoning-level failures and lose hours debugging broken agent chains. Revenue model is open-core: the single-binary daemon with local storage and detection is free (drives adoption), while the paid tier ($500–2000/mo per cluster) adds cloud-hosted pattern sharing across environments, team-wide failure knowledge bases, PagerDuty/Slack alerting integrations, SSO, and compliance audit trails. The moat is the contrastive embedding index — it gets smarter with every failure seen, creating a proprietary failure knowledge graph that competitors cannot replicate without the same trace volume.

## License

MIT
