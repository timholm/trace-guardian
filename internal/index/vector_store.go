package index

import (
	"math"
	"sort"
	"sync"
	"time"
)

// Entry holds one stored embedding with its associated metadata.
type Entry struct {
	ID        string
	TraceID   string
	StepID    string
	StepType  string
	Vector    []float64
	IsAnomaly bool // labelled as anomalous (after human/system confirmation)
	CreatedAt time.Time
}

// SearchResult is returned by nearest-neighbor queries.
type SearchResult struct {
	Entry    *Entry
	Distance float64 // cosine distance [0, 2]
}

// VectorStore is an in-memory flat vector index supporting cosine-distance
// nearest-neighbour search and basic CRUD operations.
//
// For deployments with >1M embeddings, replace the brute-force scan with
// an HNSW or IVF index. For typical LLM trace volumes (<100k steps/day)
// this is plenty fast.
type VectorStore struct {
	mu      sync.RWMutex
	entries []*Entry
	maxSize int
}

// NewVectorStore creates an empty store with the given maximum capacity.
func NewVectorStore(maxSize int) *VectorStore {
	return &VectorStore{
		entries: make([]*Entry, 0, min(maxSize, 4096)),
		maxSize: maxSize,
	}
}

// Add inserts an entry into the store. If the store is full, the oldest entry
// is evicted (FIFO ring buffer behaviour).
func (vs *VectorStore) Add(e *Entry) {
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now()
	}
	vs.mu.Lock()
	defer vs.mu.Unlock()
	if len(vs.entries) >= vs.maxSize {
		// Evict oldest (index 0).
		vs.entries = vs.entries[1:]
	}
	vs.entries = append(vs.entries, e)
}

// Size returns the number of stored entries.
func (vs *VectorStore) Size() int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()
	return len(vs.entries)
}

// KNN returns the k nearest entries to query by cosine distance.
// If filterNormal is true, only non-anomalous entries are candidates.
func (vs *VectorStore) KNN(query []float64, k int, filterNormal bool) []SearchResult {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	results := make([]SearchResult, 0, len(vs.entries))
	for _, e := range vs.entries {
		if filterNormal && e.IsAnomaly {
			continue
		}
		if len(e.Vector) != len(query) {
			continue
		}
		dist := cosineDistance(query, e.Vector)
		results = append(results, SearchResult{Entry: e, Distance: dist})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Distance < results[j].Distance
	})
	if k > len(results) {
		k = len(results)
	}
	return results[:k]
}

// KNNByType is like KNN but restricts candidates to the given step type.
func (vs *VectorStore) KNNByType(query []float64, stepType string, k int, filterNormal bool) []SearchResult {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	results := make([]SearchResult, 0)
	for _, e := range vs.entries {
		if e.StepType != stepType {
			continue
		}
		if filterNormal && e.IsAnomaly {
			continue
		}
		if len(e.Vector) != len(query) {
			continue
		}
		dist := cosineDistance(query, e.Vector)
		results = append(results, SearchResult{Entry: e, Distance: dist})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Distance < results[j].Distance
	})
	if k > len(results) {
		k = len(results)
	}
	return results[:k]
}

// MeanDistance returns the mean cosine distance of results to query.
func MeanDistance(results []SearchResult) float64 {
	if len(results) == 0 {
		return math.NaN()
	}
	var sum float64
	for _, r := range results {
		sum += r.Distance
	}
	return sum / float64(len(results))
}

// LabelAnomaly marks the entry with the given ID as anomalous.
func (vs *VectorStore) LabelAnomaly(id string, isAnomaly bool) bool {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	for _, e := range vs.entries {
		if e.ID == id {
			e.IsAnomaly = isAnomaly
			return true
		}
	}
	return false
}

// CountByType returns a map from step type to count of entries.
func (vs *VectorStore) CountByType() map[string]int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()
	out := make(map[string]int)
	for _, e := range vs.entries {
		out[e.StepType]++
	}
	return out
}

// NormalCount returns the number of non-anomalous entries.
func (vs *VectorStore) NormalCount() int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()
	var n int
	for _, e := range vs.entries {
		if !e.IsAnomaly {
			n++
		}
	}
	return n
}

func cosineDistance(a, b []float64) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 1 // max distance for zero vectors
	}
	sim := dot / (math.Sqrt(normA) * math.Sqrt(normB))
	if sim > 1 {
		sim = 1
	}
	if sim < -1 {
		sim = -1
	}
	return 1 - sim
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
