package main

import (
	"log/slog"
	"os"

	"github.com/nexora/backend/internal/cache"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/db"
	"github.com/nexora/backend/internal/http"
	"github.com/nexora/backend/internal/runtime"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()
	if cfg.JWTSecret == "dev-only-change-me-in-production-nexora-secret" && cfg.IsProd() {
		slog.Error("JWT_SECRET must be set in production")
		os.Exit(1)
	}
	database, err := db.Connect(cfg)
	if err != nil {
		slog.Error("db connect failed", "error", err)
		os.Exit(1)
	}
	if err := db.Migrate(database, cfg); err != nil {
		slog.Error("db migrate failed", "error", err)
		os.Exit(1)
	}
	if err := db.Seed(database, cfg); err != nil {
		slog.Error("db seed failed", "error", err)
		os.Exit(1)
	}
	ch := cache.New(cfg.RedisURL)
	defer ch.Close()
	rt := runtime.New(cfg.DockerHost)
	slog.Info("nexora api starting",
		"port", cfg.Port, "env", cfg.Env,
		"postgres", cfg.UsePostgres(),
		"payment_provider", func() string {
			if cfg.UseSumopod() {
				return "sumopod"
			}
			return "mock"
		}(),
		"ai_provider", func() string {
			if cfg.UseOpenAI() {
				return "openai_compatible"
			}
			return "mock"
		}(),
		"container_runtime", rt.Name(),
		"redis", cfg.RedisURL != "",
	)
	r := http.NewRouter(http.Deps{DB: database, Cfg: cfg, Cache: ch, Runtime: rt})
	if err := r.Run(":" + cfg.Port); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
