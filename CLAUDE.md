# trace-guardian

## Build & Test
- Build: make build
- Test: make test
- Language: Go

## Instructions
- Read SPEC.md for full requirements
- Implement all functionality described in SPEC.md
- Write real tests that pass
- Run make test before finishing

## Architecture

The binary is `trace-guardian` (built from `main.go` → `cmd/traced`). The `serve` subcommand is the only runtime command; it wires all components together in `cmd/traced/serve.go`:

1. `config.Load` reads JSON config (falls back to defaults)
2. `embedding.NewEncoder` — TF-IDF + random projection encoder (128-dim by default)
3. `index.NewVectorStore` — in-memory flat cosine-distance index (up to 100k entries, FIFO eviction)
4. `detection.NewDetector` — step-wise kNN anomaly scorer
5. `diagnosis.NewMatcher` — rule-based root-cause matcher with built-in playbooks
6. `api.NewServer` — HTTP server that ties ingest → detection → diagnosis → result cache

Packages under `internal/` are strictly internal. Entry points are `cmd/traced/root.go` (CLI) and `internal/api/rest_server.go` (HTTP).

Data flow: HTTP POST `/ingest` → `ingest.Handler` parses JSON/OTel → `Detector.Analyze` (encodes steps, kNN scores, loop detection) → `Matcher.Diagnose` (root causes + playbook IDs) → `AnalysisResult` stored in-memory and returned as JSON.

## Patterns

**Error handling:** Functions return `(value, error)`; the serve command wraps errors with `fmt.Errorf("context: %w", err)`. HTTP handlers call `http.Error` on bad input; internal pipeline errors return HTTP 500.

**Naming:** Exported types follow Go conventions (`NewXxx` constructors, method receivers on pointer types). Internal helpers are unexported lowercase functions within their package.

**Concurrency:** `VectorStore` and `api.Server` use `sync.RWMutex`. The encoder uses per-method locks to allow concurrent `Fit` + `Encode` calls.

**Test patterns:** Tests live alongside source in `_test.go` files within each package. Use `testing.T` directly; no test framework dependency.

## Common Tasks

- Add a new failure category: add a constant in `internal/diagnosis/root_cause.go`, add detection logic in `Matcher.Diagnose`, add a `Playbook` entry in `internal/diagnosis/playbook.go`
- Add a new ingest format: add a parse function in `internal/trace/parser.go` and a new route in `internal/ingest/http_handler.go`
- Change detection sensitivity: adjust `AnomalyThreshold`, `KNeighbors`, or `MinHistorySize` in `internal/config/config.go` defaults or in your JSON config file
- Add a new HTTP endpoint: register a handler in `internal/api/rest_server.go` `NewServer`
- Fix a detection bug: look in `internal/detection/detector.go` (orchestration) and `internal/detection/anomaly_score.go` (scoring math)
- Run tests: make test
