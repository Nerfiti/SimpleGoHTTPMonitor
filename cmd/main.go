package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"httpmon/internal/checker"
	"httpmon/internal/config"
	"httpmon/internal/reporter"
)

func main() {
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	for {
		results := checker.CheckSites(ctx, cfg.URLs, cfg.Timeout)

		if cfg.JSONOut != "" {
			if err := reporter.SaveJSONReport(results, cfg.JSONOut); err != nil {
				slog.Error("Failed to save JSON report", "error", err)
			}
		} else {
			reporter.PrintTextReport(results)
		}

		if cfg.Interval == 0 {
			break
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(cfg.Interval):
		}
	}
}
