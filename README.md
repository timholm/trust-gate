# trust-gate

Drop-in OpenAI-compatible proxy that scores LLM responses for hallucination risk using single-pass logprobs.

## What it does

trust-gate intercepts LLM API calls and applies **Semantic Token Clustering (STC)** — a technique from [arXiv 2603.20161](https://arxiv.org/abs/2603.20161) — to compute per-token, per-segment, and overall confidence scores from the `logprobs` already returned in a single generation pass. Unlike multi-sample or verifier-model approaches, STC requires no additional inference: it aggregates probability mass across semantically-equivalent tokens (e.g. "yes", "yep", "correct", "affirmative") at each position to produce a more reliable confidence signal. Responses below a configured threshold can be passed through with metadata, flagged, blocked, or routed to a human review queue via webhook.

## Install

```
go install github.com/timholm/trust-gate@latest
```

Or build from source:

```
git clone https://github.com/timholm/trust-gate.git
cd trust-gate
make build
```

## Usage

**Start the proxy (defaults: listens on :8080, proxies to https://api.openai.com):**

```
./bin/trust-gate
```

**Start with a config file:**

```
./bin/trust-gate -config config.json
```

**Send a chat completion request — same as you would to OpenAI:**

```
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $OPENAI_API_KEY" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "What is the capital of France?"}]
  }'
```

The response is standard OpenAI format with an extra `trust_gate` field:

```json
{
  "id": "chatcmpl-abc123",
  "object": "chat.completion",
  "model": "gpt-4o",
  "choices": [{
    "index": 0,
    "message": {"role": "assistant", "content": "The capital of France is Paris."},
    "finish_reason": "stop"
  }],
  "trust_gate": {
    "overall_confidence": 0.923,
    "flagged": false,
    "policy_action": "passthrough",
    "policy_reason": "confidence 0.923 meets threshold 0.700",
    "segments": [
      {
        "text": "The capital of France is Paris.",
        "confidence": 0.923,
        "start_idx": 0,
        "end_idx": 7
      }
    ]
  }
}
```

**Low-confidence response (policy action = block):**

```json
{
  "error": {
    "message": "Response blocked: confidence 0.412 below threshold 0.700",
    "type": "trust_gate_block",
    "code": "low_confidence"
  }
}
```

## API

### Proxy endpoint

```
POST /v1/chat/completions
```

Accepts standard OpenAI `ChatCompletionRequest`. trust-gate automatically injects `logprobs: true` and sets `top_logprobs` to the configured value before forwarding upstream.

**Response extension — `trust_gate` field:**

| Field | Type | Description |
|---|---|---|
| `overall_confidence` | float64 | Geometric mean of cluster-probabilities across all tokens (0–1) |
| `flagged` | bool | True if `overall_confidence` < `min_confidence` |
| `policy_action` | string | Action taken: `passthrough`, `flag`, `block`, or `route` |
| `policy_reason` | string | Human-readable explanation |
| `segments` | array | Per-segment scores (text slice, confidence, token index range) |

### Config file (JSON)

```json
{
  "listen": {
    "addr": ":8080"
  },
  "upstream": {
    "url": "https://api.openai.com",
    "api_key": "sk-...",
    "timeout": "120s"
  },
  "scoring": {
    "min_confidence": 0.7,
    "top_logprobs": 20,
    "segment_window": 20
  },
  "policy": {
    "action": "flag",
    "webhook_url": "https://review.example.com/hook",
    "route_url": "https://human-review.example.com"
  },
  "clusters": {
    "path": ""
  }
}
```

**Policy actions:**

| Action | Behavior |
|---|---|
| `passthrough` | Return response with `trust_gate` metadata attached, no intervention |
| `flag` | Same as passthrough but `flagged: true` in metadata (default) |
| `block` | Return HTTP 400 error response instead of the LLM output |
| `route` | Forward request to `route_url` (e.g. human review queue) |

**`clusters.path`** — path to a directory of custom cluster JSON files. Leave empty to use built-in clusters covering GPT, Llama, and Mistral vocabularies.

### Webhook payload

When `policy.webhook_url` is set and a policy fires, trust-gate POSTs:

```json
{
  "event_type": "low_confidence",
  "timestamp": "2026-03-24T12:00:00Z",
  "model": "gpt-4o",
  "request_id": "chatcmpl-abc123",
  "overall_confidence": 0.412,
  "segments": [...],
  "policy_action": "flag",
  "policy_reason": "confidence 0.412 below threshold 0.700",
  "response_text": "..."
}
```

## Architecture

```
trust-gate/
├── internal/
│   ├── cluster/
│   │   ├── semantic.go       ClusterMap type; AggregateClusterProb (core STC); NormalizeToken
│   │   └── vocabulary.go     BuiltinClusters() — pre-built synonym groups for GPT/Llama/Mistral
│   ├── config/
│   │   └── config.go         Config struct; Load(path) and Default() constructors
│   ├── policy/
│   │   └── engine.go         Engine; Evaluate(Result) → Decision (passthrough/flag/block/route)
│   ├── proxy/
│   │   └── openai.go         OpenAI request/response/streaming types; TrustGateMeta extension
│   ├── scoring/
│   │   └── uncertainty.go    Score() pipeline: token scoring → segment grouping → geometric mean
│   └── webhook/
│       └── notifier.go       Notifier; Send() — POSTs low_confidence events to webhook URL
```

**Data flow:**

1. Client sends OpenAI-format request to trust-gate
2. Proxy injects `logprobs: true` + `top_logprobs: N` and forwards to upstream
3. Upstream response logprobs are fed to `scoring.Score()`, which calls `cluster.AggregateClusterProb()` per token
4. `policy.Engine.Evaluate()` compares `OverallConfidence` to `min_confidence`
5. If policy fires and `webhook_url` is set, `webhook.Notifier.Send()` posts the event
6. Response is returned with `trust_gate` metadata injected, or blocked/routed per policy

## References

### Research Papers

- [arXiv 2603.20161](https://arxiv.org/abs/2603.20161) — Semantic Token Clustering (STC): the core uncertainty estimation technique used in trust-gate. STC groups vocabulary tokens into semantic equivalence classes and aggregates their probability mass from top-k logprobs at each token position, producing confidence estimates from a single generation pass without additional inference.

### Related Projects

- [ollama/ollama](https://github.com/ollama/ollama) — local LLM serving; trust-gate is compatible as an upstream target
- [open-webui/open-webui](https://github.com/open-webui/open-webui) — LLM UI with OpenAI-compatible API; can sit behind trust-gate with no code changes
- [ggml-org/llama.cpp](https://github.com/ggml-org/llama.cpp) — reference for tokenizer vocabulary structure and BPE/SentencePiece token normalization patterns
- [microsoft/generative-ai-for-beginners](https://github.com/microsoft/generative-ai-for-beginners) — reference for OpenAI API usage patterns
- [Shubhamsaboo/awesome-llm-apps](https://github.com/Shubhamsaboo/awesome-llm-apps) — reference for LLM application patterns
- [rasbt/LLMs-from-scratch](https://github.com/rasbt/LLMs-from-scratch) — reference for logprob and token probability implementation details

### Market Analysis

Enterprise AI platform teams (Series B+ startups and F500 companies) deploying LLMs for customer-facing or regulated workflows pay $500–2000/mo per deployment for a hosted SaaS proxy with usage-based scoring, or buy an enterprise license ($25k/yr) for self-hosted deployments with compliance dashboards and audit logs. The moat is zero-latency confidence scoring via single-pass STC (10–50x cheaper than multi-sample alternatives), drop-in OpenAI API compatibility requiring no code changes, and pre-built semantic cluster maps that eliminate the cold-start problem competitors face.

## License

MIT
