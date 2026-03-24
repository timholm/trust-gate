package config

import (
	"encoding/json"
	"os"
	"time"
)

// Config is the top-level configuration for trust-gate.
type Config struct {
	Listen   ListenConfig   `json:"listen"`
	Upstream UpstreamConfig `json:"upstream"`
	Scoring  ScoringConfig  `json:"scoring"`
	Policy   PolicyConfig   `json:"policy"`
	Clusters ClustersConfig `json:"clusters"`
}

type ListenConfig struct {
	Addr string `json:"addr"`
}

type UpstreamConfig struct {
	URL     string        `json:"url"`
	APIKey  string        `json:"api_key"`
	Timeout time.Duration `json:"timeout"`
}

type ScoringConfig struct {
	// MinConfidence is the threshold below which the policy action is triggered.
	MinConfidence float64 `json:"min_confidence"`
	// TopLogprobs is how many top logprobs to request from the model (max 20).
	TopLogprobs int `json:"top_logprobs"`
	// SegmentWindow is the number of tokens per scoring segment.
	SegmentWindow int `json:"segment_window"`
}

type PolicyConfig struct {
	// Action: passthrough | flag | block | route
	Action     string `json:"action"`
	WebhookURL string `json:"webhook_url"`
	// RouteURL is the upstream to forward to when action=route and confidence is low.
	RouteURL string `json:"route_url"`
}

type ClustersConfig struct {
	// Path to directory with cluster JSON files. Empty = use built-in clusters.
	Path string `json:"path"`
}

// Load reads config from path. If path is empty or file doesn't exist, returns Default.
func Load(path string) (*Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	defer f.Close()
	if err := json.NewDecoder(f).Decode(cfg); err != nil {
		return nil, err
	}
	// Apply defaults for zero values
	if cfg.Listen.Addr == "" {
		cfg.Listen.Addr = ":8080"
	}
	if cfg.Upstream.Timeout == 0 {
		cfg.Upstream.Timeout = 120 * time.Second
	}
	if cfg.Scoring.TopLogprobs == 0 {
		cfg.Scoring.TopLogprobs = 20
	}
	if cfg.Scoring.SegmentWindow == 0 {
		cfg.Scoring.SegmentWindow = 20
	}
	if cfg.Policy.Action == "" {
		cfg.Policy.Action = "flag"
	}
	return cfg, nil
}

// Default returns a config with sensible defaults.
func Default() *Config {
	return &Config{
		Listen: ListenConfig{
			Addr: ":8080",
		},
		Upstream: UpstreamConfig{
			URL:     "https://api.openai.com",
			Timeout: 120 * time.Second,
		},
		Scoring: ScoringConfig{
			MinConfidence: 0.7,
			TopLogprobs:   20,
			SegmentWindow: 20,
		},
		Policy: PolicyConfig{
			Action: "flag",
		},
	}
}
