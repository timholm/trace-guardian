package detection

import (
	"math"
	"sort"
)

// ScoreConfig holds parameters for anomaly scoring.
type ScoreConfig struct {
	// Threshold is the cosine distance above which a step is considered anomalous.
	Threshold float64
	// KNeighbors is k for kNN distance estimation.
	KNeighbors int
	// ErrorWeight multiplies the base score when a step has a non-empty Error field.
	ErrorWeight float64
	// LoopPenalty adds extra score when the same content repeats consecutively.
	LoopPenalty float64
}

func DefaultScoreConfig() ScoreConfig {
	return ScoreConfig{
		Threshold:   0.35,
		KNeighbors:  5,
		ErrorWeight: 1.5,
		LoopPenalty: 0.25,
	}
}

// KNNScore computes an anomaly score in [0,1] for a query embedding given k
// nearest-neighbour distances to the normal distribution baseline.
//
// The score uses the mean kNN distance normalised to [0,1] by a sigmoid
// centred at the threshold.
func KNNScore(knnDistances []float64, threshold float64) float64 {
	if len(knnDistances) == 0 {
		return 0.5 // no baseline = uncertain
	}
	mean := meanFloat(knnDistances)
	// Sigmoid: score = 1 / (1 + exp(-k*(x - threshold)))
	// k controls sharpness; k=20 gives a sharp transition around threshold.
	k := 20.0
	score := 1.0 / (1.0 + math.Exp(-k*(mean-threshold)))
	return score
}

// ErrorAdjust multiplies a base score by weight when hasError is true.
// The result is clamped to [0,1].
func ErrorAdjust(baseScore float64, hasError bool, weight float64) float64 {
	if !hasError {
		return baseScore
	}
	s := baseScore * weight
	if s > 1 {
		s = 1
	}
	return s
}

// LoopDetect returns the number of consecutive duplicate content windows
// found in a sequence of step contents. A window of 2+ identical steps
// indicates a potential reasoning loop.
func LoopDetect(contents []string) int {
	if len(contents) < 2 {
		return 0
	}
	loops := 0
	for i := 1; i < len(contents); i++ {
		if contents[i] == contents[i-1] {
			loops++
		}
	}
	return loops
}

// PercentileThreshold computes the p-th percentile of a distribution of scores.
// Useful for adaptive thresholding: set threshold = Percentile(historicalScores, 95).
func PercentileThreshold(scores []float64, p float64) float64 {
	if len(scores) == 0 {
		return 0.5
	}
	sorted := make([]float64, len(scores))
	copy(sorted, scores)
	sort.Float64s(sorted)
	idx := p / 100.0 * float64(len(sorted)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return sorted[lo]
	}
	frac := idx - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// OverallTraceScore computes a summary anomaly score for an entire trace
// given per-step scores. Uses the 90th-percentile step score as the trace score.
func OverallTraceScore(stepScores []float64) float64 {
	return PercentileThreshold(stepScores, 90)
}

func meanFloat(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	var s float64
	for _, v := range vs {
		s += v
	}
	return s / float64(len(vs))
}
