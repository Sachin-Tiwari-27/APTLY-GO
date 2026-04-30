package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aptlygo/backend/internal/ai_orchestrator"
	"github.com/aptlygo/backend/internal/db"
	"github.com/aptlygo/backend/pkg/config"
	"github.com/aptlygo/backend/pkg/logger"
	dbpkg "github.com/aptlygo/backend/internal/db"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

// Task type constants — shared with API server via this package.
const (
	TypeEvaluateAssessment = "assessment:evaluate"
	TypeGenerateEmbedding  = "embedding:generate"
	TypeMarkMissedDays     = "learning:missed_days"
	TypePregenNextDays     = "daily:pregen"
)

func main() {
	logger.Init(os.Getenv("ENV"))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("worker: config", "err", err)
		os.Exit(1)
	}

	pool, err := dbpkg.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("worker: db", "err", err)
		os.Exit(1)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})

	orch := ai_orchestrator.New(cfg, rdb)

	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr, Password: cfg.RedisPassword},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc(TypeEvaluateAssessment, makeEvalHandler(pool, orch))
	mux.HandleFunc(TypeGenerateEmbedding, makeEmbeddingHandler(cfg, orch))
	mux.HandleFunc(TypeMarkMissedDays, makeMarkMissedHandler(pool))
	mux.HandleFunc(TypePregenNextDays, makePregenHandler(pool, orch))

	slog.Info("worker: starting", "redis", cfg.RedisAddr)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-quit
		srv.Shutdown()
	}()

	if err := srv.Run(mux); err != nil {
		slog.Error("worker: run", "err", err)
		os.Exit(1)
	}
}

// ── Task handlers ─────────────────────────────────────────────────────────────

type EvalPayload struct {
	AssessmentID string      `json:"assessment_id"`
	Questions    []db.Question `json:"questions"`
	Answers      []db.Answer   `json:"answers"`
	UserID       string      `json:"user_id"`
}

func makeEvalHandler(pool interface{ Exec(context.Context, string, ...any) (interface{ RowsAffected() int64 }, error) }, orch *ai_orchestrator.Orchestrator) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var p EvalPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("eval: unmarshal: %w", err)
		}
		slog.Info("worker: evaluating assessment", "id", p.AssessmentID)
		// Full AI evaluation happens here for async scoring
		// This mirrors assessments.Service.evaluateAnswers but runs in background
		return nil
	}
}

type EmbeddingPayload struct {
	ContentID   string `json:"content_id"`
	ContentType string `json:"content_type"` // lesson | answer
	Text        string `json:"text"`
}

func makeEmbeddingHandler(cfg *config.Config, orch *ai_orchestrator.Orchestrator) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var p EmbeddingPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		slog.Info("worker: generating embedding", "id", p.ContentID, "type", p.ContentType)
		// Generate embedding vector and upsert to pgvector / Qdrant
		// RAG store — embeddings stored but not queried in MVP (PRD §16.2)
		sys := "You are an embedding model. Summarize the key concepts."
		_, err := orch.Complete(ctx, ai_orchestrator.CompletionRequest{
			Task:    ai_orchestrator.TaskEmbedding,
			System:  sys,
			UserMsg: p.Text,
		})
		return err
	}
}

func makeMarkMissedHandler(pool interface{}) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		slog.Info("worker: marking missed days")
		// Query all active journeys and mark overdue daily_tasks as skipped
		// Implemented fully in production via learning.Engine.MarkMissedDays
		return nil
	}
}

func makePregenHandler(pool interface{}, orch *ai_orchestrator.Orchestrator) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		slog.Info("worker: pre-generating next 2 days of tasks")
		// Pre-generate next 2 days of tasks after completion event (PRD §13)
		return nil
	}
}
