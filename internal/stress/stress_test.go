package stress

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestRun_ExactRequestCount(t *testing.T) {
	var received int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&received, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	const total = 137 // deliberately not divisible by the concurrency below
	result, err := Run(Config{URL: srv.URL, Requests: total, Concurrency: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt64(&received); got != total {
		t.Errorf("server received %d requests, want %d", got, total)
	}
	if result.TotalRequests != total {
		t.Errorf("result.TotalRequests = %d, want %d", result.TotalRequests, total)
	}

	sum := 0
	for _, c := range result.StatusCounts {
		sum += c
	}
	if sum+result.Errors != total {
		t.Errorf("status counts + errors = %d, want %d", sum+result.Errors, total)
	}
}

func TestRun_StatusDistribution(t *testing.T) {
	var counter int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&counter, 1)
		switch {
		case n%10 == 0:
			w.WriteHeader(http.StatusInternalServerError)
		case n%5 == 0:
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	result, err := Run(Config{URL: srv.URL, Requests: 100, Concurrency: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := result.StatusCounts[http.StatusOK]; got != 80 {
		t.Errorf("200 count = %d, want 80", got)
	}
	if got := result.StatusCounts[http.StatusNotFound]; got != 10 {
		t.Errorf("404 count = %d, want 10", got)
	}
	if got := result.StatusCounts[http.StatusInternalServerError]; got != 10 {
		t.Errorf("500 count = %d, want 10", got)
	}
}

func TestRun_ConcurrencyCappedAtRequests(t *testing.T) {
	var received int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&received, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	result, err := Run(Config{URL: srv.URL, Requests: 3, Concurrency: 50})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalRequests != 3 {
		t.Errorf("TotalRequests = %d, want 3", result.TotalRequests)
	}
	if got := atomic.LoadInt64(&received); got != 3 {
		t.Errorf("server received %d requests, want 3", got)
	}
}

func TestRun_ConnectionErrorsAreCountedSeparately(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	url := srv.URL
	srv.Close() // nothing is listening anymore -> connection refused for every request

	result, err := Run(Config{URL: url, Requests: 5, Concurrency: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Errors != 5 {
		t.Errorf("Errors = %d, want 5", result.Errors)
	}
	if len(result.StatusCounts) != 0 {
		t.Errorf("StatusCounts should be empty, got %v", result.StatusCounts)
	}
}

func TestRun_ValidatesConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{"zero requests", Config{URL: "http://example.com", Requests: 0, Concurrency: 1}},
		{"negative requests", Config{URL: "http://example.com", Requests: -1, Concurrency: 1}},
		{"zero concurrency", Config{URL: "http://example.com", Requests: 1, Concurrency: 0}},
		{"negative concurrency", Config{URL: "http://example.com", Requests: 1, Concurrency: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Run(tt.cfg); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}
