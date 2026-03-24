// Package scoring computes per-token, per-segment, and overall confidence scores
// using the Semantic Token Clustering (STC) method.
//
// Algorithm (single-pass, logprobs only):
//  1. For each generated token, aggregate the probability mass of its semantic cluster
//     across the top-k logprob candidates at that position.
//  2. Per-segment confidence = geometric mean of token cluster-probs in the segment.
//  3. Overall confidence = geometric mean of all per-segment confidences.
//
// Reference: arXiv 2603.20161
package scoring

import (
	"math"
	"strings"

	"github.com/timholm/trust-gate/internal/cluster"
)

// TokenScore holds the STC confidence for a single generated token.
type TokenScore struct {
	Token      string  // generated token string
	RawLogprob float64 // log probability of the generated token
	ClusterProb float64 // aggregated cluster probability (STC confidence)
}

// SegmentScore holds confidence for a contiguous slice of tokens (a "segment").
type SegmentScore struct {
	Text       string  // concatenated text of the segment
	Confidence float64 // geometric mean of token ClusterProbs in segment
	StartIdx   int     // first token index (0-based)
	EndIdx     int     // last token index (inclusive)
}

// Result contains the full STC scoring output for a model response.
type Result struct {
	Tokens            []TokenScore   // per-token scores
	Segments          []SegmentScore // per-segment scores
	OverallConfidence float64        // geometric mean across all tokens
	Flagged           bool           // true if OverallConfidence < threshold
}

// TopLogprobEntry is a single entry from the model's top-k logprobs.
type TopLogprobEntry struct {
	Token   string
	Logprob float64
}

// TokenLogprob is the model's output for one generated token position.
type TokenLogprob struct {
	Token       string
	Logprob     float64
	TopLogprobs []TopLogprobEntry
}

// Score runs STC scoring on a sequence of token logprobs.
// segmentWindow controls how many tokens are grouped into each segment;
// threshold is the minimum overall confidence before Flagged is set.
func Score(tokens []TokenLogprob, cm *cluster.ClusterMap, segmentWindow int, threshold float64) Result {
	if len(tokens) == 0 {
		return Result{OverallConfidence: 1.0}
	}
	if segmentWindow <= 0 {
		segmentWindow = 20
	}

	tokenScores := scoreTokens(tokens, cm)
	segments := buildSegments(tokenScores, tokens, segmentWindow)
	overall := geometricMean(collectConfidences(tokenScores))

	return Result{
		Tokens:            tokenScores,
		Segments:          segments,
		OverallConfidence: overall,
		Flagged:           overall < threshold,
	}
}

// scoreTokens computes the STC cluster probability for each token.
func scoreTokens(tokens []TokenLogprob, cm *cluster.ClusterMap) []TokenScore {
	scores := make([]TokenScore, len(tokens))
	for i, t := range tokens {
		topMap := make(map[string]float64, len(t.TopLogprobs))
		for _, entry := range t.TopLogprobs {
			topMap[entry.Token] = entry.Logprob
		}
		// If the token itself is not in top-k, add it so AggregateClusterProb has it.
		if _, ok := topMap[t.Token]; !ok && t.Logprob != 0 {
			topMap[t.Token] = t.Logprob
		}

		cp := cluster.AggregateClusterProb(t.Token, topMap, cm)
		scores[i] = TokenScore{
			Token:       t.Token,
			RawLogprob:  t.Logprob,
			ClusterProb: cp,
		}
	}
	return scores
}

// buildSegments groups token scores into fixed-size windows, splitting also at
// sentence boundaries (periods, exclamation marks, question marks, newlines).
func buildSegments(scores []TokenScore, tokens []TokenLogprob, window int) []SegmentScore {
	if len(scores) == 0 {
		return nil
	}

	var segments []SegmentScore
	start := 0

	for i := 0; i < len(scores); i++ {
		atBoundary := isSentenceBoundary(tokens[i].Token)
		windowFull := (i-start+1) >= window
		lastToken := i == len(scores)-1

		if atBoundary || windowFull || lastToken {
			end := i
			seg := buildSegment(scores, tokens, start, end)
			segments = append(segments, seg)
			start = i + 1
		}
	}

	return segments
}

func buildSegment(scores []TokenScore, tokens []TokenLogprob, start, end int) SegmentScore {
	var sb strings.Builder
	for i := start; i <= end; i++ {
		sb.WriteString(tokens[i].Token)
	}

	confs := make([]float64, 0, end-start+1)
	for i := start; i <= end; i++ {
		confs = append(confs, scores[i].ClusterProb)
	}

	return SegmentScore{
		Text:       sb.String(),
		Confidence: geometricMean(confs),
		StartIdx:   start,
		EndIdx:     end,
	}
}

// isSentenceBoundary returns true if the token ends a sentence.
func isSentenceBoundary(token string) bool {
	t := strings.TrimSpace(token)
	if len(t) == 0 {
		return false
	}
	last := t[len(t)-1]
	return last == '.' || last == '!' || last == '?' || last == '\n'
}

// geometricMean computes the geometric mean of values, floored at a small epsilon
// to avoid log(0) issues.
func geometricMean(values []float64) float64 {
	if len(values) == 0 {
		return 1.0
	}
	const eps = 1e-9
	sum := 0.0
	for _, v := range values {
		if v < eps {
			v = eps
		}
		sum += math.Log(v)
	}
	return math.Exp(sum / float64(len(values)))
}

// collectConfidences extracts ClusterProb from a slice of TokenScores.
func collectConfidences(scores []TokenScore) []float64 {
	out := make([]float64, len(scores))
	for i, s := range scores {
		out[i] = s.ClusterProb
	}
	return out
}
