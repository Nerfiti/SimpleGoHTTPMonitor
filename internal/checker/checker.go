package checker

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type SiteStatus struct {
	URL     string
	Status  int
	Latency time.Duration
	Error   error
}

func CheckSites(ctx context.Context, urls []string, timeout time.Duration) <-chan SiteStatus {
	ch := make(chan SiteStatus)
	var wg sync.WaitGroup

	client := &http.Client{Timeout: timeout}

	for _, url := range urls {
		wg.Add(1)
		go func() {
			defer wg.Done()

			request, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
			start := time.Now()
			resp, err := client.Do(request)
			latency := time.Since(start)

			status := http.StatusServiceUnavailable
			if resp != nil {
				status = resp.StatusCode
			}

			ch <- SiteStatus{
				URL:     url,
				Status:  status,
				Latency: latency,
				Error:   err,
			}
		}()
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch
}
