package usecase

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// TestRunExecutesRequestedCountWithinConcurrency verifica a quantidade total e o limite simultâneo.
func TestRunExecutesRequestedCountWithinConcurrency(t *testing.T) {
	const requests = 18
	const concurrency = 4
	var completed atomic.Int64
	var active atomic.Int64
	var maximumActive atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		current := active.Add(1)
		for maximum := maximumActive.Load(); current > maximum; maximum = maximumActive.Load() {
			if maximumActive.CompareAndSwap(maximum, current) {
				break
			}
		}
		defer active.Add(-1)
		time.Sleep(10 * time.Millisecond)
		switch completed.Add(1) % 3 {
		case 1:
			writer.WriteHeader(http.StatusNotFound)
		case 2:
			writer.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	report, err := Run(server.URL, requests, concurrency, server.Client(), logger)
	if err != nil {
		t.Fatalf("Run retornou erro: %v", err)
	}
	if report.Completed != requests {
		t.Errorf("quantidade concluída = %d, esperado %d", report.Completed, requests)
	}
	if report.Status200+report.StatusCodes[http.StatusNotFound]+report.StatusCodes[http.StatusInternalServerError] != requests {
		t.Errorf("distribuição de status não totaliza %d: %+v", requests, report.StatusCodes)
	}
	if got := maximumActive.Load(); got > concurrency || got < 2 {
		t.Errorf("máximo de chamadas simultâneas = %d, esperado entre 2 e %d", got, concurrency)
	}
	if report.Failed != 0 {
		t.Errorf("requisições com falha = %d, esperado 0", report.Failed)
	}
}

// TestRunRejectsInvalidInput verifica a validação de parâmetros essenciais.
func TestRunRejectsInvalidInput(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := &http.Client{}
	tests := []struct {
		name        string
		target      string
		requests    int
		concurrency int
	}{
		{name: "URL inválida", target: "ftp://example.com", requests: 1, concurrency: 1},
		{name: "sem requisições", target: "http://example.com", requests: 0, concurrency: 1},
		{name: "sem concorrência", target: "http://example.com", requests: 1, concurrency: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Run(test.target, test.requests, test.concurrency, client, logger)
			if err == nil {
				t.Fatalf("Run deveria rejeitar a entrada %q", test.name)
			}
		})
	}
}
