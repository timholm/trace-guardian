package config

import (
	"encoding/json"
	"os"
	"time"
)

// Config holds all runtime configuration for trace-guardian.
type Config struct {
	Server    ServerConfig    `json:"server"`
	Storage   StorageConfig   `json:"storage"`
	Detection DetectionConfig `json:"detection"`
	Embedding EmbeddingConfig `json:"embedding"`
}

type ServerConfig struct {
	HTTPAddr string `json:"http_addr"` // e.g. ":8080"
	GRPCAddr string `json:"grpc_addr"` // e.g. ":9090"
}

type StorageConfig struct {
	DataDir         string        `json:"data_dir"`
	RetentionPeriod time.Duration `json:"retention_period"`
	MaxTraces       int           `json:"max_traces"`
}

type DetectionConfig struct {
	// AnomalyThreshold is the cosine distance above which a step is flagged.
	AnomalyThreshold float64 `json:"anomaly_threshold"`
	// MinHistorySize is the minimum number of stored traces before detection is active.
	MinHistorySize int `json:"min_history_size"`
	// KNeighbors is k for kNN anomaly scoring.
	KNeighbors int `json:"k_neighbors"`
}

type EmbeddingConfig struct {
	// Dim is the output embedding dimensionality after random projection.
	Dim int `json:"dim"`
	// VocabSize caps the TF-IDF vocabulary.
	VocabSize int `json:"vocab_size"`
	// RandomSeed for reproducible projections.
	RandomSeed int64 `json:"random_seed"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			HTTPAddr: ":8080",
			GRPCAddr: ":9090",
		},
		Storage: StorageConfig{
			DataDir:         "./data",
			RetentionPeriod: 30 * 24 * time.Hour,
			MaxTraces:       100_000,
		},
		Detection: DetectionConfig{
			AnomalyThreshold: 0.35,
			MinHistorySize:   20,
			KNeighbors:       5,
		},
		Embedding: EmbeddingConfig{
			Dim:        128,
			VocabSize:  10_000,
			RandomSeed: 42,
		},
	}
}

// Load reads config from a JSON file, falling back to defaults for missing fields.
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
	return cfg, nil
}
