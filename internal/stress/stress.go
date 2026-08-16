// Package stress implements a concurrent HTTP load-testing engine.
package stress

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Config holds the parameters for a load test run.
type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Timeout     time.Duration
}

// Result holds the aggregated outcome of a load test run.
type Result struct {
	URL           string
	TotalRequests int
	Concurrency   int
	Duration      time.Duration
	StatusCounts  map[int]int
	Errors        int
}

// Run executes the load test described by cfg and returns the aggregated result.
// It guarantees that exactly cfg.Requests HTTP requests are attempted, spread
// across cfg.Concurrency concurrent workers.
func Run(cfg Config) (*Result, error) {
	if cfg.Requests <= 0 {
		return nil, fmt.Errorf("requests deve ser maior que zero")
	}
	if cfg.Concurrency <= 0 {
		return nil, fmt.Errorf("concurrency deve ser maior que zero")
	}

	concurrency := cfg.Concurrency
	if concurrency > cfg.Requests {
		concurrency = cfg.Requests
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	client := &http.Client{Timeout: timeout}

	var (
		statusMu     sync.Mutex
		statusCounts = make(map[int]int)
		errorCount   int64
		remaining    = int64(cfg.Requests)
		wg           sync.WaitGroup
	)

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if atomic.AddInt64(&remaining, -1) < 0 {
					return
				}
				status, err := doRequest(client, cfg.URL)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}
				statusMu.Lock()
				statusCounts[status]++
				statusMu.Unlock()
			}
		}()
	}

	wg.Wait()
	duration := time.Since(start)

	return &Result{
		URL:           cfg.URL,
		TotalRequests: cfg.Requests,
		Concurrency:   cfg.Concurrency,
		Duration:      duration,
		StatusCounts:  statusCounts,
		Errors:        int(errorCount),
	}, nil
}

func doRequest(client *http.Client, url string) (int, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	// Drain the body so the underlying connection can be reused.
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}
