package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestRunCountsRedirectsWithoutFollowingThem garante que cada chamada produza apenas uma requisição HTTP.
func TestRunCountsRedirectsWithoutFollowingThem(t *testing.T) {
	var redirectRequests atomic.Int64
	var destinationRequests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/redirect" {
			redirectRequests.Add(1)
			http.Redirect(writer, request, "/destination", http.StatusFound)
			return
		}
		destinationRequests.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	var output bytes.Buffer
	var errorOutput bytes.Buffer
	err := Run([]string{
		fmt.Sprintf("--url=%s/redirect", server.URL),
		"--requests=3",
		"--concurrency=2",
	}, &output, &errorOutput)
	if err != nil {
		t.Fatalf("Run retornou erro: %v", err)
	}
	numberOfDashes := 115
	separator := strings.Repeat("-", numberOfDashes)
	if got := strings.Count(output.String(), separator); got != 2 {
		t.Errorf("quantidade de linhas separadoras de %d caracteres = %d, esperado 2", numberOfDashes, got)
	}
	if !strings.Contains(output.String(), "URL acessada: "+server.URL+"/redirect") {
		t.Errorf("relatório não contém a URL acessada: %s", output.String())
	}
	if !strings.Contains(output.String(), "Total de requests realizados: 3") {
		t.Errorf("relatório não contabilizou todas as chamadas: %s", output.String())
	}
	if !strings.Contains(output.String(), "HTTP 302: 3") {
		t.Errorf("relatório não contabilizou os redirecionamentos: %s", output.String())
	}
	if got := redirectRequests.Load(); got != 3 {
		t.Errorf("requisições ao endpoint de redirecionamento = %d, esperado 3", got)
	}
	if got := destinationRequests.Load(); got != 0 {
		t.Errorf("requisições extras ao destino do redirecionamento = %d, esperado 0", got)
	}
}
