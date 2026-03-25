package embedding

import (
	"math"
)

// ContrastiveLoss computes the NT-Xent (normalized temperature-scaled cross-entropy)
// loss used in SimCLR-style contrastive learning.
//
// anchor is a unit-norm embedding.
// positives are unit-norm embeddings of "same class" (normal or anomalous).
// negatives are unit-norm embeddings of the "other class".
// temperature controls the sharpness of the distribution.
//
// Returns the mean loss over all anchor-positive pairs.
func ContrastiveLoss(anchor []float64, positives, negatives [][]float64, temperature float64) float64 {
	if len(positives) == 0 {
		return 0
	}
	if temperature <= 0 {
		temperature = 0.07
	}

	var totalLoss float64
	for _, pos := range positives {
		sim_pos := CosineSimilarity(anchor, pos) / temperature

		// Denominator: sum over all negatives + the positive itself.
		denom := math.Exp(sim_pos)
		for _, neg := range negatives {
			sim_neg := CosineSimilarity(anchor, neg) / temperature
			denom += math.Exp(sim_neg)
		}
		if denom == 0 {
			continue
		}
		totalLoss += -math.Log(math.Exp(sim_pos) / denom)
	}
	return totalLoss / float64(len(positives))
}

// AugmentText creates a simple augmented view of a text for contrastive training
// by randomly dropping tokens (simulated via a deterministic hash-based mask).
// This is used to generate positive pairs without requiring labelled data.
func AugmentTokens(tokens []string, dropRate float64, seed uint64) []string {
	if dropRate <= 0 {
		return tokens
	}
	out := make([]string, 0, len(tokens))
	for i, t := range tokens {
		// Simple deterministic pseudo-random decision per (seed, index).
		h := fnv1a(seed, uint64(i))
		threshold := uint64(dropRate * float64(^uint64(0)))
		if h > threshold {
			out = append(out, t)
		}
	}
	return out
}

func fnv1a(seed, val uint64) uint64 {
	const (
		offset = uint64(14695981039346656037)
		prime  = uint64(1099511628211)
	)
	h := offset ^ seed
	h = (h ^ val) * prime
	return h
}

// PairwiseSimilarityMatrix computes an NxN cosine-similarity matrix for a batch
// of unit-norm embeddings. Used for batch contrastive loss evaluation.
func PairwiseSimilarityMatrix(embeddings [][]float64) [][]float64 {
	n := len(embeddings)
	mat := make([][]float64, n)
	for i := range mat {
		mat[i] = make([]float64, n)
		for j := range mat[i] {
			if i == j {
				mat[i][j] = 1.0
			} else {
				mat[i][j] = CosineSimilarity(embeddings[i], embeddings[j])
			}
		}
	}
	return mat
}

// BatchNTXentLoss computes the NT-Xent loss for a batch where embeddings[2i]
// and embeddings[2i+1] are positive pairs (augmented views of the same input).
// Returns the mean loss across all anchors.
func BatchNTXentLoss(embeddings [][]float64, temperature float64) float64 {
	n := len(embeddings)
	if n < 2 || n%2 != 0 {
		return 0
	}
	if temperature <= 0 {
		temperature = 0.07
	}

	sim := PairwiseSimilarityMatrix(embeddings)
	var totalLoss float64

	for i := 0; i < n; i++ {
		// Positive pair index: if i is even, its pair is i+1; else i-1.
		var posIdx int
		if i%2 == 0 {
			posIdx = i + 1
		} else {
			posIdx = i - 1
		}

		numerator := math.Exp(sim[i][posIdx] / temperature)
		var denom float64
		for j := 0; j < n; j++ {
			if j == i {
				continue
			}
			denom += math.Exp(sim[i][j] / temperature)
		}
		if denom == 0 {
			continue
		}
		totalLoss += -math.Log(numerator / denom)
	}
	return totalLoss / float64(n)
}
