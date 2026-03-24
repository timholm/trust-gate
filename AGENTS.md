# trust-gate

## Overview

trust-gate is an OpenAI-compatible API proxy (single Go binary) that intercepts LLM responses and applies Semantic Token Clustering (STC) to compute hallucination risk scores from the logprobs already returned in a single generation pass. It is intended for teams deploying LLMs in production (healthcare, finance, legal, support) who need lightweight, zero-latency confidence scoring without additional model inference. Responses below a configurable confidence threshold can be passed through with metadata, flagged, blocked, or routed to a human review queue via webhook.

## Quick Start

```
make build
make test
./bin/trust-gate --help
```

To run against the default upstream (https://api.openai.com) on port 8080:

```
./bin/trust-gate
```

To run with a config file:

```
./bin/trust-gate -config config.json
```

## Key Files

| File | Description |
|---|---|
| `internal/cluster/semantic.go` | `ClusterMap` type; `AggregateClusterProb` (core STC operation); `NormalizeToken` for BPE/SentencePiece canonicalization |
| `internal/cluster/vocabulary.go` | `BuiltinClusters()` — pre-built synonym groups for GPT, Llama, Mistral vocabularies (affirmations, negations, hedging, numbers, etc.) |
| `internal/config/config.go` | `Config` struct with all sub-configs; `Load(path string)` reads JSON with zero-value defaults; `Default()` returns baseline config |
| `internal/policy/engine.go` | `Engine` and `Evaluate(scoring.Result) Decision`; four actions: `passthrough`, `flag`, `block`, `route` |
| `internal/proxy/openai.go` | All OpenAI-compatible types: `ChatCompletionRequest`, `ChatCompletionResponse`, `TrustGateMeta`, streaming types, `ErrorResponse` |
| `internal/scoring/uncertainty.go` | `Score(tokens, cm, segmentWindow, threshold) Result` — full STC pipeline: token scoring, segment grouping, geometric mean aggregation |
| `internal/webhook/notifier.go` | `Notifier` and `Send()` — POSTs `Event` JSON to configured webhook URL on policy fire |

## How to Extend

**Add a synonym cluster:**
Edit `internal/cluster/vocabulary.go`, add `cm.AddSynonymGroup([]string{"token1", "token2", ...})` inside `BuiltinClusters()`.

**Add a policy action:**
Add a constant in `internal/policy/engine.go` (`ActionXxx Action = "xxx"`), then handle the new case in `Engine.Evaluate()`.

**Change scoring behavior:**
Edit `internal/scoring/uncertainty.go`:
- Per-token scoring: `scoreTokens()`
- Segment boundary logic: `buildSegments()` / `isSentenceBoundary()`
- Confidence aggregation: `geometricMean()`

**Add a config option:**
Add the field to the appropriate sub-struct in `internal/config/config.go`, set a sensible default in both `Default()` and the zero-value check block inside `Load()`.

**Add a new upstream format (e.g. Anthropic):**
Add a new file under `internal/proxy/` with request/response types mirroring the upstream API, then wire it into the handler in `cmd/trust-gate/main.go`.

## Testing

Run all tests:
```
make test
```

Which runs:
```
go test ./...
```

**Adding new tests:**
- Use table-driven tests (`[]struct{ ... }` with `t.Run`)
- For cluster tests: construct a `ClusterMap`, call `AggregateClusterProb`, assert the result
- For scoring tests: build a `[]scoring.TokenLogprob` slice with synthetic logprobs, call `scoring.Score()`, assert `OverallConfidence` and segment counts
- For policy tests: construct an `Engine` via `NewEngine()`, call `Evaluate()` with synthetic `scoring.Result` values, assert `Decision.Action` and `Decision.Triggered`
- For config tests: write a temporary JSON file, call `config.Load()`, assert field values
