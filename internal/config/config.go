package config

import (
	"flag"
	"log/slog"
	"os"
	"time"
)

type Config struct {
	URLs     []string
	Timeout  time.Duration
	Interval time.Duration
	JSONOut  string
}

func Load() *Config {
	cfg := &Config{}

	flag.DurationVar(&cfg.Timeout, "timeout", 5*time.Second, "HTTP request timeout")
	flag.DurationVar(&cfg.Interval, "interval", 0, "Run checks periodically (e.g., 10s)")
	flag.StringVar(&cfg.JSONOut, "json", "", "Save report to JSON file")
	flag.Parse()

	cfg.URLs = flag.Args()
	if len(cfg.URLs) == 0 {
		slog.Error("No URLs provided")
		os.Exit(1)
	}

	return cfg
}
