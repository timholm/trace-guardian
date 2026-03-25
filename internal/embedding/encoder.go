package embedding

import (
	"math"
	"math/rand"
	"sort"
	"sync"

	"github.com/timholm/trace-guardian/internal/trace"
)

// Encoder converts trace steps into dense float vectors using TF-IDF
// followed by a random projection to a fixed dimension.
//
// The random projection preserves cosine distances approximately
// (Johnson-Lindenstrauss lemma) and is fast to compute.
type Encoder struct {
	mu        sync.RWMutex
	vocab     map[string]int // token → column index
	idf       []float64      // idf[i] = log((N+1)/(df[i]+1)) + 1
	df        []int          // document frequency per token
	docCount  int            // total docs seen
	projection [][]float64  // random projection matrix [vocabSize x dim]
	dim       int
	vocabSize int
	rng       *rand.Rand
	frozen    bool // once frozen, no new tokens added
}

// NewEncoder creates an Encoder with the given output dimensionality and vocab cap.
func NewEncoder(dim, vocabSize int, seed int64) *Encoder {
	e := &Encoder{
		vocab:     make(map[string]int),
		dim:       dim,
		vocabSize: vocabSize,
		rng:       rand.New(rand.NewSource(seed)),
	}
	// Pre-allocate projection; rows are added as vocabulary grows.
	return e
}

// Fit updates the vocabulary and document frequencies with tokens from text.
// Call this during an initial training/warm-up phase.
func (e *Encoder) Fit(text string) {
	tokens := trace.Tokenize(text)
	seen := make(map[string]bool)
	for _, tok := range tokens {
		if seen[tok] {
			continue
		}
		seen[tok] = true
		e.mu.Lock()
		if _, ok := e.vocab[tok]; !ok && len(e.vocab) < e.vocabSize {
			idx := len(e.vocab)
			e.vocab[tok] = idx
			e.df = append(e.df, 0)
			e.idf = append(e.idf, 0)
			// Add a new row to the projection matrix (Gaussian random vector).
			row := make([]float64, e.dim)
			for j := range row {
				row[j] = e.rng.NormFloat64() / math.Sqrt(float64(e.dim))
			}
			e.projection = append(e.projection, row)
		}
		if idx, ok := e.vocab[tok]; ok {
			e.df[idx]++
		}
		e.mu.Unlock()
	}
	e.mu.Lock()
	e.docCount++
	e.mu.Unlock()
	e.recomputeIDF()
}

// recomputeIDF updates the IDF weights based on current document frequencies.
func (e *Encoder) recomputeIDF() {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := float64(e.docCount)
	for i := range e.idf {
		e.idf[i] = math.Log((n+1)/(float64(e.df[i])+1)) + 1
	}
}

// Encode converts a text string into a unit-norm embedding vector.
func (e *Encoder) Encode(text string) []float64 {
	tokens := trace.Tokenize(text)
	tf := e.termFrequency(tokens)

	e.mu.RLock()
	defer e.mu.RUnlock()

	// Build TF-IDF sparse vector and project to dense.
	dense := make([]float64, e.dim)
	for tok, freq := range tf {
		idx, ok := e.vocab[tok]
		if !ok {
			continue
		}
		weight := freq * e.idf[idx]
		row := e.projection[idx]
		for j := range dense {
			dense[j] += weight * row[j]
		}
	}
	return l2Normalize(dense)
}

// EncodeStep embeds a trace step by combining its type and textual content.
func (e *Encoder) EncodeStep(s *trace.Step) []float64 {
	text := trace.StepText(s)
	return e.Encode(text)
}

func (e *Encoder) termFrequency(tokens []string) map[string]float64 {
	counts := make(map[string]int)
	for _, t := range tokens {
		counts[t]++
	}
	tf := make(map[string]float64, len(counts))
	total := float64(len(tokens))
	if total == 0 {
		return tf
	}
	for t, c := range counts {
		tf[t] = float64(c) / total
	}
	return tf
}

// VocabSize returns the current number of known tokens.
func (e *Encoder) VocabSize() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.vocab)
}

// TopTokens returns the n most frequent tokens (by document frequency).
func (e *Encoder) TopTokens(n int) []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	type entry struct {
		tok string
		df  int
	}
	entries := make([]entry, 0, len(e.vocab))
	for tok, idx := range e.vocab {
		entries = append(entries, entry{tok, e.df[idx]})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].df > entries[j].df
	})
	if n > len(entries) {
		n = len(entries)
	}
	out := make([]string, n)
	for i := range out {
		out[i] = entries[i].tok
	}
	return out
}

// l2Normalize returns a unit-norm copy of v. Zero vectors are returned unchanged.
func l2Normalize(v []float64) []float64 {
	var norm float64
	for _, x := range v {
		norm += x * x
	}
	if norm == 0 {
		return v
	}
	norm = math.Sqrt(norm)
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = x / norm
	}
	return out
}

// CosineSimilarity returns the cosine similarity between two unit-norm vectors.
// Both inputs must be the same length.
func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot float64
	for i := range a {
		dot += a[i] * b[i]
	}
	// Clamp to [-1, 1] to handle floating-point drift.
	if dot > 1 {
		dot = 1
	}
	if dot < -1 {
		dot = -1
	}
	return dot
}

// CosineDistance returns 1 - CosineSimilarity, in [0, 2].
func CosineDistance(a, b []float64) float64 {
	return 1 - CosineSimilarity(a, b)
}
