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

	"github.com/example/ssh-script-manager/internal/config"
	"github.com/example/ssh-script-manager/internal/handler"
	"github.com/example/ssh-script-manager/internal/repository"
	"github.com/example/ssh-script-manager/internal/service"
	"github.com/example/ssh-script-manager/internal/sshclient"
	"github.com/example/ssh-script-manager/internal/templates"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	ctx := context.Background()

	repo, err := repository.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer repo.Close()

	if err := repo.Migrate(ctx); err != nil {
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}

	sshFactory := sshclient.NewFactory(cfg.SSH)
	tmpl := templates.New()
	createService := service.NewCreateService(
		repo,
		sshFactory,
		tmpl,
		cfg.CallbackURL,
		cfg.CallbackToken,
		cfg.AgentBinaryPath,
		cfg.RemoteAgentDir,
		cfg.RemoteScriptDir,
	)

	createHandler := handler.NewCreateHandler(createService)
	callbackHandler := handler.NewCallbackHandler(repo, cfg.CallbackToken)

	createServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           createHandler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	callbackServer := &http.Server{
		Addr:              cfg.CallbackAddr,
		Handler:           callbackHandler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 2)
	go func() {
		logger.Info("create API started", "addr", cfg.HTTPAddr)
		if err := createServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	go func() {
		logger.Info("callback API started", "addr", cfg.CallbackAddr)
		if err := callbackServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		logger.Error("server stopped unexpectedly", "error", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_ = createServer.Shutdown(shutdownCtx)
	_ = callbackServer.Shutdown(shutdownCtx)
	logger.Info("server stopped")
}
