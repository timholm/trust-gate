// Package webhook sends trust-gate events to external review queues.
package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/timholm/trust-gate/internal/policy"
	"github.com/timholm/trust-gate/internal/scoring"
)

// Event is the payload sent to a webhook endpoint when a policy fires.
type Event struct {
	EventType         string            `json:"event_type"` // "low_confidence"
	Timestamp         time.Time         `json:"timestamp"`
	Model             string            `json:"model"`
	RequestID         string            `json:"request_id,omitempty"`
	OverallConfidence float64           `json:"overall_confidence"`
	Segments          []scoring.SegmentScore `json:"segments"`
	PolicyAction      string            `json:"policy_action"`
	PolicyReason      string            `json:"policy_reason"`
	ResponseText      string            `json:"response_text,omitempty"`
}

// Notifier sends webhook events to a configured URL.
type Notifier struct {
	url    string
	client *http.Client
}

// NewNotifier creates a Notifier. webhookURL may be empty (disables sending).
func NewNotifier(webhookURL string) *Notifier {
	return &Notifier{
		url: webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Send posts an event to the configured webhook URL.
// It is a no-op if the URL is empty.
func (n *Notifier) Send(ctx context.Context, result scoring.Result, decision policy.Decision, model, requestID, responseText string) error {
	if n.url == "" {
		return nil
	}

	evt := Event{
		EventType:         "low_confidence",
		Timestamp:         time.Now().UTC(),
		Model:             model,
		RequestID:         requestID,
		OverallConfidence: result.OverallConfidence,
		Segments:          result.Segments,
		PolicyAction:      string(decision.Action),
		PolicyReason:      decision.Reason,
		ResponseText:      responseText,
	}

	body, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("webhook: marshal event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("webhook: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "trust-gate/1.0")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: send: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook: server returned %d", resp.StatusCode)
	}
	return nil
}
