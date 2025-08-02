package reporter

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"httpmon/internal/checker"
)

type Report struct {
	URL     string        `json:"url"`
	Status  int           `json:"status"`
	Latency time.Duration `json:"latency_ms"`
	Error   string        `json:"error,omitempty"`
}

func PrintTextReport(results <-chan checker.SiteStatus) {
	for res := range results {
		if res.Error != nil {
			slog.Error("Site check failed", "url", res.URL, "error", res.Error)
		} else {
			slog.Info("Site check OK", "url", res.URL, "status", res.Status, "latency", res.Latency)
		}
	}
}

func SaveJSONReport(results <-chan checker.SiteStatus, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	var reports []Report
	for res := range results {
		reports = append(reports, Report{
			URL:     res.URL,
			Status:  res.Status,
			Latency: res.Latency,
			Error:   fmt.Sprintf("%v", res.Error),
		})
	}

	return json.NewEncoder(file).Encode(reports)
}
