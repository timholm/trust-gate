// Package cluster implements Semantic Token Clustering (STC) for LLM uncertainty estimation.
//
// STC groups vocabulary tokens into semantic equivalence classes. When a model generates
// a token, the probability mass spread across semantically-equivalent tokens in the top-k
// candidates is aggregated, yielding a more accurate confidence estimate than the raw
// token logprob alone.
//
// Reference: arXiv 2603.20161
package cluster

import (
	"math"
	"strings"
	"unicode"
)

// ClusterMap maps token strings to semantic cluster IDs.
// Tokens that share a cluster are treated as semantically equivalent:
// their probabilities are summed when computing confidence at a given position.
type ClusterMap struct {
	tokenToCluster map[string]int
	clusterCount   int
}

// NewClusterMap creates an empty ClusterMap.
func NewClusterMap() *ClusterMap {
	return &ClusterMap{
		tokenToCluster: make(map[string]int),
	}
}

// Size returns the number of distinct clusters.
func (m *ClusterMap) Size() int {
	return m.clusterCount
}

// TokenCount returns the number of tokens in the map.
func (m *ClusterMap) TokenCount() int {
	return len(m.tokenToCluster)
}

// GetOrCreate returns the cluster ID for token, creating a new singleton cluster if needed.
func (m *ClusterMap) GetOrCreate(token string) int {
	key := NormalizeToken(token)
	if id, ok := m.tokenToCluster[key]; ok {
		return id
	}
	id := m.clusterCount
	m.clusterCount++
	m.tokenToCluster[key] = id
	return id
}

// Get returns the cluster ID for token, or -1 if token has no cluster.
func (m *ClusterMap) Get(token string) int {
	key := NormalizeToken(token)
	if id, ok := m.tokenToCluster[key]; ok {
		return id
	}
	return -1
}

// Assign places token into an existing cluster.
func (m *ClusterMap) Assign(token string, clusterID int) {
	key := NormalizeToken(token)
	m.tokenToCluster[key] = clusterID
	if clusterID >= m.clusterCount {
		m.clusterCount = clusterID + 1
	}
}

// AddSynonymGroup creates a single cluster for all tokens in the group.
// The first token's cluster ID is used (or created); all others are merged into it.
func (m *ClusterMap) AddSynonymGroup(tokens []string) {
	if len(tokens) == 0 {
		return
	}
	baseID := m.GetOrCreate(tokens[0])
	for _, tok := range tokens[1:] {
		m.Assign(tok, baseID)
	}
}

// NormalizeToken returns a canonical key for token lookup.
// This collapses BPE artifacts (leading spaces, case) so that " yes", "Yes", "YES"
// all map to the same key "yes".
func NormalizeToken(token string) string {
	// Strip BPE prefix artifacts: space, underscore, ▁ (SentencePiece)
	s := strings.TrimLeft(token, " _▁\t")
	// Lowercase
	s = strings.ToLower(s)
	// Remove non-printable characters
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsPrint(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// AggregateClusterProb computes the total probability mass of the semantic cluster
// that token belongs to, by summing exp(logprob) across all top-k candidates that
// share the same cluster.
//
// This is the core STC operation: instead of using the raw token probability,
// we aggregate probability mass across all semantically-equivalent tokens,
// giving a more reliable confidence signal.
//
// topLogprobs maps each candidate token to its log probability at this position.
// Returns a value in [0, 1].
func AggregateClusterProb(token string, topLogprobs map[string]float64, cm *ClusterMap) float64 {
	clusterID := cm.Get(token)

	if clusterID == -1 {
		// Token not in cluster map: fall back to its own probability.
		if lp, ok := topLogprobs[token]; ok {
			return clamp01(math.Exp(lp))
		}
		// Token not in top-k either; use a floor probability.
		return 0.005
	}

	total := 0.0
	for candidate, logprob := range topLogprobs {
		if cm.Get(candidate) == clusterID {
			total += math.Exp(logprob)
		}
	}

	if total == 0.0 {
		// Cluster members not in top-k; fall back to token's own probability.
		if lp, ok := topLogprobs[token]; ok {
			return clamp01(math.Exp(lp))
		}
		return 0.005
	}

	return clamp01(total)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
