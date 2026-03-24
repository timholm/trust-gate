// Package policy evaluates trust-gate scoring results and applies configured actions.
package policy

import (
	"fmt"

	"github.com/timholm/trust-gate/internal/scoring"
)

// Action represents what the proxy should do with a low-confidence response.
type Action string

const (
	// ActionPassthrough returns the response unchanged (metadata still added).
	ActionPassthrough Action = "passthrough"
	// ActionFlag adds a flagged marker to the response but still returns it.
	ActionFlag Action = "flag"
	// ActionBlock refuses the response with an error.
	ActionBlock Action = "block"
	// ActionRoute re-sends the request to an alternative (human-review) endpoint.
	ActionRoute Action = "route"
)

// Decision is the result of evaluating a policy against a scoring result.
type Decision struct {
	Action    Action
	Triggered bool    // true if the policy fired (confidence below threshold)
	Reason    string  // human-readable explanation
	RouteURL  string  // populated when Action == ActionRoute
}

// Engine evaluates scoring results and produces policy decisions.
type Engine struct {
	action        Action
	minConfidence float64
	routeURL      string
}

// NewEngine creates a policy engine.
// action must be one of: passthrough, flag, block, route.
// minConfidence is the threshold below which the policy fires.
func NewEngine(action string, minConfidence float64, routeURL string) (*Engine, error) {
	a := Action(action)
	switch a {
	case ActionPassthrough, ActionFlag, ActionBlock, ActionRoute:
	default:
		return nil, fmt.Errorf("unknown policy action %q: must be passthrough, flag, block, or route", action)
	}
	if minConfidence < 0 || minConfidence > 1 {
		return nil, fmt.Errorf("min_confidence must be between 0 and 1, got %f", minConfidence)
	}
	return &Engine{
		action:        a,
		minConfidence: minConfidence,
		routeURL:      routeURL,
	}, nil
}

// Evaluate decides what to do with a response given its scoring result.
func (e *Engine) Evaluate(result scoring.Result) Decision {
	if result.OverallConfidence >= e.minConfidence {
		// Confidence is acceptable; pass through regardless of configured action.
		return Decision{
			Action:    ActionPassthrough,
			Triggered: false,
			Reason:    fmt.Sprintf("confidence %.3f meets threshold %.3f", result.OverallConfidence, e.minConfidence),
		}
	}

	reason := fmt.Sprintf("confidence %.3f below threshold %.3f", result.OverallConfidence, e.minConfidence)
	return Decision{
		Action:    e.action,
		Triggered: true,
		Reason:    reason,
		RouteURL:  e.routeURL,
	}
}

// MinConfidence returns the configured threshold.
func (e *Engine) MinConfidence() float64 {
	return e.minConfidence
}
