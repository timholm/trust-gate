// Package proxy implements the OpenAI-compatible HTTP proxy with STC scoring.
package proxy

import "encoding/json"

// --- Request types ---

// ChatCompletionRequest is the OpenAI /v1/chat/completions request body.
type ChatCompletionRequest struct {
	Model            string         `json:"model"`
	Messages         []Message      `json:"messages"`
	Temperature      *float64       `json:"temperature,omitempty"`
	TopP             *float64       `json:"top_p,omitempty"`
	N                *int           `json:"n,omitempty"`
	Stream           bool           `json:"stream"`
	Stop             interface{}    `json:"stop,omitempty"`
	MaxTokens        *int           `json:"max_tokens,omitempty"`
	Logprobs         bool           `json:"logprobs"`
	TopLogprobs      *int           `json:"top_logprobs,omitempty"`
	PresencePenalty  *float64       `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64       `json:"frequency_penalty,omitempty"`
	User             string         `json:"user,omitempty"`
	// Pass-through for any additional fields we don't explicitly handle.
	Extra map[string]json.RawMessage `json:"-"`
}

// Message is an OpenAI chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}

// --- Response types ---

// ChatCompletionResponse is the OpenAI /v1/chat/completions response body.
type ChatCompletionResponse struct {
	ID                string       `json:"id"`
	Object            string       `json:"object"`
	Created           int64        `json:"created"`
	Model             string       `json:"model"`
	SystemFingerprint string       `json:"system_fingerprint,omitempty"`
	Choices           []Choice     `json:"choices"`
	Usage             *Usage       `json:"usage,omitempty"`
	TrustGate         *TrustGateMeta `json:"trust_gate,omitempty"`
}

// Choice is one completion choice in the response.
type Choice struct {
	Index        int          `json:"index"`
	Message      Message      `json:"message"`
	Logprobs     *ChoiceLogprobs `json:"logprobs,omitempty"`
	FinishReason string       `json:"finish_reason"`
}

// ChoiceLogprobs contains token-level logprob information for a choice.
type ChoiceLogprobs struct {
	Content []TokenLogprob `json:"content"`
}

// TokenLogprob is the logprob data for a single generated token.
type TokenLogprob struct {
	Token       string           `json:"token"`
	Logprob     float64          `json:"logprob"`
	Bytes       []int            `json:"bytes,omitempty"`
	TopLogprobs []TopLogprobItem `json:"top_logprobs"`
}

// TopLogprobItem is one entry in the top-k candidates at a token position.
type TopLogprobItem struct {
	Token   string  `json:"token"`
	Logprob float64 `json:"logprob"`
	Bytes   []int   `json:"bytes,omitempty"`
}

// Usage contains token usage statistics.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// --- TrustGate extension ---

// TrustGateMeta is injected into the response by the proxy.
type TrustGateMeta struct {
	OverallConfidence float64         `json:"overall_confidence"`
	Flagged           bool            `json:"flagged"`
	PolicyAction      string          `json:"policy_action"`
	PolicyReason      string          `json:"policy_reason"`
	Segments          []SegmentMeta   `json:"segments,omitempty"`
}

// SegmentMeta is the per-segment confidence score for a slice of the response.
type SegmentMeta struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	StartIdx   int     `json:"start_idx"`
	EndIdx     int     `json:"end_idx"`
}

// ErrorResponse is an OpenAI-compatible error response body.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code,omitempty"`
}

// --- Streaming types ---

// StreamChunk is a single server-sent event chunk.
type StreamChunk struct {
	ID      string          `json:"id"`
	Object  string          `json:"object"`
	Created int64           `json:"created"`
	Model   string          `json:"model"`
	Choices []StreamChoice  `json:"choices"`
}

// StreamChoice is one choice in a streaming chunk.
type StreamChoice struct {
	Index        int           `json:"index"`
	Delta        Delta         `json:"delta"`
	Logprobs     *ChoiceLogprobs `json:"logprobs,omitempty"`
	FinishReason *string       `json:"finish_reason"`
}

// Delta is the incremental content in a streaming chunk.
type Delta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}
