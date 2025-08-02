package config

import (
	"bufio"
	"flag"
	"log/slog"
	"os"
	"strings"
	"time"
)

type Config struct {
	URLs     []string
	Timeout  time.Duration
	Interval time.Duration
	JSONOut  string
	File     string
}

func Load() *Config {
	cfg := &Config{}

	flag.DurationVar(&cfg.Timeout, "timeout", 5*time.Second, "HTTP request timeout")
	flag.DurationVar(&cfg.Interval, "interval", 0, "Run checks periodically (e.g., 10s)")
	flag.StringVar(&cfg.JSONOut, "json", "", "Save report to JSON file")
	flag.StringVar(&cfg.File, "f", "", "Read URLs from file")
	flag.Parse()

	cfg.URLs = flag.Args()

	if cfg.File != "" {
		fileURLs, err := readURLsFromFile(cfg.File)
		if err != nil {
			slog.Error("Failed to read URLs from file", "error", err)
		} else {
			cfg.URLs = append(cfg.URLs, fileURLs...)
		}
	}

	if len(cfg.URLs) == 0 {
		slog.Error("No URLs provided")
		os.Exit(1)
	}

	return cfg
}

func readURLsFromFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		url := strings.TrimSpace(scanner.Text())
		if url != "" && !strings.HasPrefix(url, "#") {
			urls = append(urls, url)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return urls, nil
}
