package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/artarts36/postgres-backup/internal/application"
	"github.com/artarts36/postgres-backup/internal/config"
	"github.com/artarts36/postgres-backup/internal/metrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	results := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to parse environment variables", slog.Any("err", err))
		return 1
	}

	metricsCollector, err := createMetricsCollector(cfg.MetricsServer)
	if err != nil {
		slog.Error("failed to create metrics collector", slog.Any("err", err))
		return 1
	}

	app, err := application.NewApp(cfg, metricsCollector, results)
	if err != nil {
		slog.Error("failed to create application", slog.Any("err", err))
		return 1
	}

	defer func() {
		if cerr := app.Close(); cerr != nil {
			slog.Error("failed to close application", slog.Any("err", cerr))
		}
	}()

	ctx := context.Background()

	err = app.Run(ctx)
	if ferr := metricsCollector.Flush(ctx); ferr != nil {
		slog.ErrorContext(ctx, "[main] failed to flush metrics", slog.Any("err", ferr))
	}

	if err != nil {
		slog.ErrorContext(ctx, "[main] failed to run application", slog.Any("err", err))
		return 1
	}

	return 0
}

func createMetricsCollector(
	metricsServer string,
) (metrics.Collector, error) {
	if metricsServer == "" {
		return metrics.NoopCollector{}, nil
	}

	registry := prometheus.NewRegistry()
	collector := metrics.NewPrometheusCollector("postgresbackup")

	if err := registry.Register(collectors.NewBuildInfoCollector()); err != nil {
		return nil, fmt.Errorf("register build info: %w", err)
	}

	if err := registry.Register(collector); err != nil {
		return nil, fmt.Errorf("register prometheus collector: %w", err)
	}

	return metrics.NewPushPrometheusCollector(collector, metricsServer, registry), nil
}
