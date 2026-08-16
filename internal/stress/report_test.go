package stress

import (
	"bytes"
	"strings"
	"testing"
)

func TestResultPrint(t *testing.T) {
	r := &Result{
		URL:           "http://example.com",
		TotalRequests: 10,
		Concurrency:   2,
		StatusCounts:  map[int]int{200: 7, 404: 2, 500: 1},
	}

	var buf bytes.Buffer
	r.Print(&buf)
	out := buf.String()

	for _, want := range []string{
		"http://example.com",
		"Total de requests:       10",
		"Requests com status 200: 7",
		"404: 2",
		"500: 1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, out)
		}
	}
}

func TestResultPrint_NoOtherStatuses(t *testing.T) {
	r := &Result{
		URL:           "http://example.com",
		TotalRequests: 5,
		Concurrency:   1,
		StatusCounts:  map[int]int{200: 5},
	}

	var buf bytes.Buffer
	r.Print(&buf)
	if !strings.Contains(buf.String(), "nenhum") {
		t.Error("expected 'nenhum' when there are no non-200 statuses")
	}
}

func TestResultPrint_ConnectionErrorsLine(t *testing.T) {
	r := &Result{
		URL:           "http://example.com",
		TotalRequests: 5,
		Concurrency:   1,
		StatusCounts:  map[int]int{200: 3},
		Errors:        2,
	}

	var buf bytes.Buffer
	r.Print(&buf)
	if !strings.Contains(buf.String(), "Erros de conexão") {
		t.Error("expected connection-errors line to be printed when Errors > 0")
	}
}

func TestResultPrint_NoConnectionErrorsLineWhenZero(t *testing.T) {
	r := &Result{
		URL:           "http://example.com",
		TotalRequests: 5,
		Concurrency:   1,
		StatusCounts:  map[int]int{200: 5},
		Errors:        0,
	}

	var buf bytes.Buffer
	r.Print(&buf)
	if strings.Contains(buf.String(), "Erros de conexão") {
		t.Error("did not expect connection-errors line when Errors == 0")
	}
}
