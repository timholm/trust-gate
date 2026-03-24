# trust-gate

**Language:** Go
**Source:** https://arxiv.org/abs/2603.20161
**Estimated lines:** 5200

## Problem

Teams deploying LLMs in production (healthcare, finance, legal, support) have no lightweight way to detect when a response is likely hallucinated or unreliable — existing uncertainty methods require expensive multi-sample inference or separate verifier models, making them impractical at scale.

## Solution

Trust-gate is an OpenAI-compatible API proxy (single Go binary) that intercepts LLM responses, applies Semantic Token Clustering to compute per-segment and overall confidence scores using only the logprobs from a single generation pass, and returns enriched responses with uncertainty metadata. It ships with pre-computed semantic cluster maps for major tokenizer vocabularies (Llama, GPT, Mistral) and can optionally block, flag, or route low-confidence responses to human review queues via webhooks. Drop-in compatible with any app already using OpenAI or Ollama APIs — zero model changes required.

## Expected Files

["cmd/trust-gate/main.go","internal/proxy/handler.go","internal/proxy/streaming.go","internal/proxy/openai.go","internal/proxy/ollama.go","internal/cluster/semantic.go","internal/cluster/prefix.go","internal/cluster/vocabulary.go","internal/cluster/loader.go","internal/scoring/uncertainty.go","internal/scoring/calibration.go","internal/scoring/aggregate.go","internal/config/config.go","internal/config/defaults.go","internal/policy/engine.go","internal/policy/actions.go","internal/webhook/notifier.go","internal/store/sqlite.go","internal/store/migrations.go","internal/dashboard/server.go","internal/dashboard/api.go","internal/dashboard/static/index.html","internal/dashboard/static/app.js","internal/metrics/prometheus.go","tools/build-clusters/main.go","tools/build-clusters/tokenizer.go","go.mod","Dockerfile","clusters/llama3.json.gz","clusters/gpt4o.json.gz"]

## Research Papers

This product is based on the following research papers. READ these to understand the technique you are implementing:

- 2603.20161


## Reference Implementations

Existing repos that informed this design. STUDY these for prior art and patterns to improve on:

- ollama/ollama
- ggml-org/llama.cpp
- open-webui/open-webui
- https://github.com/ollama/ollama
- https://github.com/open-webui/open-webui
- https://github.com/microsoft/generative-ai-for-beginners
- https://github.com/Shubhamsaboo/awesome-llm-apps
- https://github.com/ggml-org/llama.cpp
- https://github.com/firecrawl/firecrawl
- https://github.com/rasbt/LLMs-from-scratch


## Market Analysis

Enterprise AI platform teams (Series B+ startups and F500 companies) deploying LLMs for customer-facing or regulated workflows pay $500-2000/mo per deployment for a hosted SaaS proxy with usage-based scoring, or buy an enterprise license ($25k/yr) for self-hosted deployments with compliance dashboards and audit logs. The moat is zero-latency confidence scoring via single-pass STC (10-50x cheaper than multi-sample alternatives), drop-in OpenAI API compatibility requiring no code changes, and pre-built semantic cluster maps that eliminate the cold-start problem competitors face.
