package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aptlygo/backend/internal/ai_orchestrator"
	"github.com/aptlygo/backend/internal/assessments"
	"github.com/aptlygo/backend/internal/daily"
	dbpkg "github.com/aptlygo/backend/internal/db"
	"github.com/aptlygo/backend/internal/files"
	"github.com/aptlygo/backend/internal/gamification"
	"github.com/aptlygo/backend/internal/journeys"
	"github.com/aptlygo/backend/internal/learning"
	"github.com/aptlygo/backend/internal/middleware"
	"github.com/aptlygo/backend/internal/nodes"
	"github.com/aptlygo/backend/internal/users"
	"github.com/aptlygo/backend/pkg/config"
	"github.com/aptlygo/backend/pkg/logger"
	"github.com/redis/go-redis/v9"
	"github.com/rs/cors"
)

func main() {
	logger.Init(os.Getenv("ENV"))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("api: config load failed", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// ── Database ──────────────────────────────────────────────────────────────
	pool, err := dbpkg.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("api: db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	// ── Redis ─────────────────────────────────────────────────────────────────
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Error("api: redis ping failed", "err", err)
		os.Exit(1)
	}
	defer rdb.Close()

	// ── AI Orchestrator ───────────────────────────────────────────────────────
	orch := ai_orchestrator.New(cfg, rdb)

	// ── Repositories ──────────────────────────────────────────────────────────
	usersRepo    := users.NewRepository(pool)
	nodesRepo    := nodes.NewRepository(pool)
	journeysRepo := journeys.NewRepository(pool)
	assessRepo   := assessments.NewRepository(pool)
	dailyRepo    := daily.NewRepository(pool)
	gamiRepo     := gamification.NewRepository(pool)

	// ── Services (dependency order) ───────────────────────────────────────────
	gamiSvc  := gamification.NewService(gamiRepo)
	learnEng := learning.NewEngine(pool, nodesRepo)
	nodesSvc := nodes.NewService(nodesRepo, orch, gamiSvc, learnEng)
	usersSvc := users.NewService(usersRepo, cfg.JWTSecret, cfg.JWTExpiryHours)
	jSvc     := journeys.NewService(journeysRepo, nodesRepo, orch)
	assessSvc := assessments.NewService(assessRepo, orch)
	dailySvc  := daily.NewService(dailyRepo, orch)

	// ── Middleware ────────────────────────────────────────────────────────────
	authMw := middleware.Auth(cfg.JWTSecret)
	wrapAuth := func(h http.Handler) http.Handler { return authMw(h) }

	// ── Router ────────────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok","service":"aptlygo-api"}`)
	})

	// Module handlers
	users.NewHandler(usersSvc).Register(mux, wrapAuth)
	journeys.NewHandler(jSvc).Register(mux, wrapAuth)
	nodes.NewHandler(nodesSvc).Register(mux, wrapAuth)
	assessments.NewHandler(assessSvc).Register(mux, wrapAuth)
	daily.NewHandler(dailySvc).Register(mux, wrapAuth)
	gamification.NewHandler(gamiSvc).Register(mux, wrapAuth)
	files.NewHandler(cfg.UploadDir, orch).Register(mux, wrapAuth)

	// ── CORS ──────────────────────────────────────────────────────────────────
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "https://aptlygo.dev"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}).Handler(middleware.Recover(middleware.RequestID(mux)))

	// ── Server ────────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second, // longer for AI calls
		IdleTimeout:  120 * time.Second,
	}

	slog.Info("api: starting", "port", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("api: server error", "err", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("api: shutting down gracefully")
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutCtx)
}
