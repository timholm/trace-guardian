package traced

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/timholm/trace-guardian/internal/api"
	"github.com/timholm/trace-guardian/internal/config"
	"github.com/timholm/trace-guardian/internal/detection"
	"github.com/timholm/trace-guardian/internal/diagnosis"
	"github.com/timholm/trace-guardian/internal/embedding"
	"github.com/timholm/trace-guardian/internal/index"
	"github.com/timholm/trace-guardian/internal/trace"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the trace-guardian daemon",
	RunE:  runServe,
}

func runServe(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	enc := embedding.NewEncoder(cfg.Embedding.Dim, cfg.Embedding.VocabSize, cfg.Embedding.RandomSeed)
	store := index.NewVectorStore(cfg.Storage.MaxTraces)
	scoreCfg := detection.ScoreConfig{
		Threshold:   cfg.Detection.AnomalyThreshold,
		KNeighbors:  cfg.Detection.KNeighbors,
		ErrorWeight: 1.5,
		LoopPenalty: 0.25,
	}
	detector := detection.NewDetector(enc, store, scoreCfg, cfg.Detection.MinHistorySize)
	matcher := diagnosis.NewMatcher()

	onTrace := func(t *trace.Trace) (*trace.AnalysisResult, error) {
		result := detector.Analyze(t)
		causes, playbooks := matcher.Diagnose(t, result)
		result.RootCauses = causes
		result.Playbooks = playbooks
		return result, nil
	}

	srv := api.NewServer(cfg.Server.HTTPAddr, onTrace, matcher)

	// Handle shutdown gracefully.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		fmt.Println("\nShutting down...")
		os.Exit(0)
	}()

	return srv.Start()
}
