package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/govikovgleb/subscription_go/internal/config"
	"github.com/govikovgleb/subscription_go/internal/handlers"
	"github.com/govikovgleb/subscription_go/internal/repository"
	"github.com/govikovgleb/subscription_go/internal/router"
	"github.com/govikovgleb/subscription_go/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}

	repo := repository.NewSubscriptionRepository(db)
	svc := service.NewSubscriptionService(repo)
	handler := handlers.NewSubscriptionHandler(svc)
	mux := router.New(handler, cfg)

	port := cfg.Port

	slog.Info("starting server", "port", port)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		if err := sqlDB.Close(); err != nil {
			slog.Error("failed to close db connection", "error", err)
		}
	} else {
		slog.Error("failed to get db connection", "error", err)
	}
}
