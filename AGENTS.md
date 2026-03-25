# trace-guardian

## Overview

trace-guardian is a lightweight Go daemon for platform engineering teams running LLM multi-agent systems in production. It ingests reasoning traces from any multi-agent framework (LangChain, Dify, CrewAI, custom, OpenTelemetry) via HTTP, builds contrastive embeddings of agent reasoning steps using TF-IDF + random projection, detects step-wise anomalies with kNN scoring against a baseline of normal traces, and returns automated root-cause diagnosis with actionable remediation playbooks — all from a single binary with no external database required.

## Quick Start

```
make build
make test
./trace-guardian --help
./trace-guardian serve
```

## Key Files

| File | Description |
|------|-------------|
| `main.go` | Entry point — calls `traced.Execute()` |
| `cmd/traced/root.go` | Cobra root command; registers `serve` subcommand and `--config` flag |
| `cmd/traced/serve.go` | Wires all components (encoder, store, detector, matcher, server) and starts HTTP daemon |
| `internal/config/config.go` | `Config` struct, `Default()`, `Load(path)` — JSON config with fallback to defaults |
| `internal/trace/schema.go` | All core types: `Trace`, `Step`, `StepType`, `Framework`, `AnalysisResult`, `Anomaly`, `RootCause` |
| `internal/trace/parser.go` | `ParseJSON`, `ParseJSONStream` (NDJSON), `FromOTelSpans`, `Tokenize`, `StepText` |
| `internal/trace/normalizer.go` | Step ordering, field sanitization, deduplication |
| `internal/embedding/encoder.go` | TF-IDF encoder with Gaussian random projection; `Fit`, `Encode`, `EncodeStep` |
| `internal/embedding/contrastive.go` | Contrastive loss helpers for normal/anomaly embedding separation |
| `internal/index/vector_store.go` | In-memory flat cosine-distance vector index; `Add`, `KNN`, `KNNByType`, `NormalCount`, `LabelAnomaly` |
| `internal/detection/anomaly_score.go` | Scoring primitives: `KNNScore` (sigmoid), `ErrorAdjust`, `LoopDetect`, `OverallTraceScore` (p90) |
| `internal/detection/detector.go` | `Detector.Analyze` — encodes each step, queries kNN, applies error/loop adjustments, assembles `AnalysisResult` |
| `internal/diagnosis/root_cause.go` | `Matcher.Diagnose` — maps anomalies to failure categories with evidence and confidence scores |
| `internal/diagnosis/playbook.go` | Built-in remediation knowledge base; `PlaybookForCategory`, `AllPlaybooks` |
| `internal/ingest/http_handler.go` | HTTP ingest handler: `POST /ingest`, `POST /ingest/otel`, `POST /ingest/batch` |
| `internal/api/rest_server.go` | REST server: routes, in-memory result cache, `/health`, `/stats`, `/playbooks`, `/results/` |

## How to Extend

**Add a new failure category:**
1. Add a `Category*` constant in `internal/diagnosis/root_cause.go`
2. Add detection logic in `Matcher.Diagnose` in the same file
3. Add a `Playbook` entry in `internal/diagnosis/playbook.go`

**Add a new ingest format:**
1. Add a parse function in `internal/trace/parser.go` (return `*trace.Trace, error`)
2. Register a new route in `internal/ingest/http_handler.go` `RegisterRoutes`

**Add a new HTTP endpoint:**
Register a handler in `internal/api/rest_server.go` inside `NewServer`.

**Tune detection sensitivity:**
Modify defaults in `internal/config/config.go` `Default()`, or override via JSON config file passed with `--config`. Key parameters: `anomaly_threshold` (cosine distance cutoff, default 0.35), `k_neighbors` (default 5), `min_history_size` (default 20).

**Add a new step type:**
Add a `StepType*` constant in `internal/trace/schema.go`. No other changes needed — the encoder and detector handle unknown types via the full-store KNN fallback.

Follow existing patterns: unexported helpers within their package, `sync.RWMutex` for shared state, `fmt.Errorf("context: %w", err)` for error wrapping.

## Testing

Run all tests:
```
make test
```

Add tests in `_test.go` files alongside the source file being tested. Use the standard `testing` package — no external test framework. For HTTP handler tests, use `httptest.NewRecorder()` and `httptest.NewServer()` from `net/http/httptest`. For detection/embedding tests, construct the types directly (no mocks needed — all components are pure functions or have simple interfaces).
