package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"astra-study-go/internal/ai/gemini"
	"astra-study-go/internal/config"
	"astra-study-go/internal/service"
	"astra-study-go/internal/storage/sqlite"
	"astra-study-go/internal/web"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("error cargando configuración", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		logger.Error("error inicializando base de datos", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			logger.Error("error cerrando base de datos", "error", closeErr)
		}
	}()

	repo := sqlite.NewRepository(db)
	aiClient := gemini.NewClient(cfg.GeminiAPIKey, cfg.GeminiModel)
	examSvc := service.NewExamService(repo, aiClient)

	handler, err := web.NewHandler(examSvc, logger)
	if err != nil {
		logger.Error("error inicializando interfaz web", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      150 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("servidor Astra Study Go iniciado", "url", "http://localhost:"+cfg.Port)
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		logger.Info("apagando servidor...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
			logger.Error("error durante apagado", "error", shutdownErr)
		}
	case serveErr := <-errCh:
		if serveErr != nil {
			logger.Error("error fatal en servidor HTTP", "error", serveErr)
			os.Exit(1)
		}
	}
}
