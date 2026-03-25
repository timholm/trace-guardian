# trace-guardian

**Language:** Go
**Source:** https://arxiv.org/abs/2603.21522
**Estimated lines:** 6500

## Problem

Teams deploying LLM multi-agent systems in production have no way to detect, diagnose, or mitigate reasoning-level failures in real time — traditional APM tools only see HTTP status codes, not broken chains of thought or inter-agent coordination breakdowns.

## Solution

Trace Guardian is a lightweight daemon that ingests reasoning traces from any multi-agent framework (LangChain, Dify, CrewAI, custom) via OpenTelemetry-compatible SDK or HTTP API, builds contrastive embeddings of agent reasoning patterns using unsupervised learning on historical traces, and provides real-time step-wise failure detection with automated root-cause diagnosis and mitigation playbooks. It ships as a single Go binary with an embedded vector index — no external database required for small deployments — and exposes a gRPC streaming API for alerting and a web dashboard for trace exploration.

## Expected Files

["main.go","cmd/traced/root.go","cmd/traced/serve.go","cmd/traced/ingest.go","internal/trace/parser.go","internal/trace/schema.go","internal/trace/normalizer.go","internal/embedding/encoder.go","internal/embedding/contrastive.go","internal/embedding/onnx_runtime.go","internal/index/vector_store.go","internal/index/cluster.go","internal/detection/detector.go","internal/detection/stepwise.go","internal/detection/anomaly_score.go","internal/diagnosis/matcher.go","internal/diagnosis/root_cause.go","internal/diagnosis/playbook.go","internal/mitigation/engine.go","internal/mitigation/actions.go","internal/ingest/otel_receiver.go","internal/ingest/http_handler.go","internal/ingest/sdk_adapters.go","internal/api/grpc_server.go","internal/api/grpc_stream.go","internal/api/rest_server.go","internal/api/proto/guardian.proto","internal/storage/badger_store.go","internal/storage/retention.go","internal/dashboard/server.go","internal/dashboard/embed.go","internal/config/config.go","internal/config/defaults.go","pkg/sdk/go/client.go","pkg/sdk/go/trace.go","pkg/sdk/python/traceguardian/__init__.py","pkg/sdk/python/traceguardian/client.py","pkg/sdk/python/traceguardian/langchain.py","pkg/sdk/python/traceguardian/dify.py","web/dashboard/index.html","web/dashboard/app.js","Dockerfile","go.mod"]

## Research Papers

This product is based on the following research papers. READ these to understand the technique you are implementing:

- 2603.21522


## Reference Implementations

Existing repos that informed this design. STUDY these for prior art and patterns to improve on:

- langchain-ai/langchain
- langgenius/dify
- ollama/ollama
- open-webui/open-webui
- https://github.com/ollama/ollama
- https://github.com/huggingface/transformers
- https://github.com/f/prompts.chat
- https://github.com/langgenius/dify
- https://github.com/langchain-ai/langchain
- https://github.com/open-webui/open-webui
- https://github.com/affaan-m/everything-claude-code


## Market Analysis

The buyer is platform engineering teams at companies running multi-agent LLM systems in production (fintech, healthcare, enterprise automation) who currently have zero visibility into reasoning-level failures and lose hours debugging broken agent chains. Revenue model is open-core: the single-binary daemon with local storage and detection is free (drives adoption), while the paid tier ($500-2000/mo per cluster) adds cloud-hosted pattern sharing across environments, team-wide failure knowledge bases, PagerDuty/Slack alerting integrations, SSO, and compliance audit trails. The moat is the contrastive embedding index — it gets smarter with every failure seen, creating a proprietary failure knowledge graph that competitors cannot replicate without the same trace volume.
