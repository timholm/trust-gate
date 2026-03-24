# trust-gate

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

The proxy pipeline flows through four internal packages:

1. **`internal/proxy`** — HTTP handler, OpenAI request/response types, `TrustGateMeta` extension field, streaming types
2. **`internal/scoring`** — `Score()` takes `[]TokenLogprob` + a `ClusterMap` and returns `Result` with per-token scores, segments, and `OverallConfidence`
3. **`internal/cluster`** — `ClusterMap` maps token strings → cluster IDs; `AggregateClusterProb` is the STC core; `BuiltinClusters()` provides the default synonym vocabulary
4. **`internal/policy`** — `Engine.Evaluate(Result)` compares `OverallConfidence` to `min_confidence` and returns a `Decision` (passthrough / flag / block / route)
5. **`internal/webhook`** — `Notifier.Send()` POSTs `Event` JSON to the configured URL when a policy fires
6. **`internal/config`** — `Config` struct, `Load(path string)` reads JSON with defaults applied for zero values

Entry point: `cmd/trust-gate/main.go` (binary output: `bin/trust-gate`)

## Patterns

- **Error handling**: errors wrapped with `fmt.Errorf("context: %w", err)`; `os.IsNotExist` used for optional config files
- **Zero values**: config `Load()` applies defaults for any zero-value fields after JSON decode
- **Token normalization**: `cluster.NormalizeToken()` strips BPE/SentencePiece prefixes (space, `_`, `▁`) and lowercases before map lookups — call this consistently when adding tokens to a ClusterMap
- **Geometric mean**: used for both segment confidence and overall confidence; `1e-9` epsilon floor prevents `log(0)`
- **Test patterns**: table-driven tests; test `BuiltinClusters()` via `AggregateClusterProb`; test `Engine.Evaluate` with synthetic `scoring.Result` values

## Common Tasks

- **Add a new policy action**: add a constant to `internal/policy/engine.go`, handle it in `Engine.Evaluate()`
- **Add synonym clusters**: add `cm.AddSynonymGroup([]string{...})` in `internal/cluster/vocabulary.go`
- **Change scoring algorithm**: edit `internal/scoring/uncertainty.go` — `scoreTokens()`, `buildSegments()`, or `geometricMean()`
- **Add a new config field**: add to the appropriate sub-struct in `internal/config/config.go` and set a default in `Default()` and `Load()`
- **Fix a proxy bug**: start in `internal/proxy/openai.go` for type issues or `cmd/trust-gate/main.go` for handler logic
- **Run tests**: make test
