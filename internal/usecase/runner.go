// Package usecase implementa a execução das regras de teste de carga.
package usecase

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/denispolastri/stresstest/internal/domain"
)

// HTTPDoer descreve o comportamento HTTP necessário para executar o teste.
type HTTPDoer interface {
	// Get envia uma requisição GET para o endereço informado.
	Get(url string) (*http.Response, error)
}

// requestResult representa o resultado individual de uma requisição.
type requestResult struct {
	// id identifica a requisição dentro da execução.
	id int
	// status contém o código HTTP recebido, quando disponível.
	status int
	// duration mede o tempo gasto pela requisição.
	duration time.Duration
	// err contém um erro de transporte ou leitura, se houver.
	err error
}

// Run distribui exatamente a quantidade solicitada de requisições entre os workers.
func Run(target string, requests, concurrency int, client HTTPDoer, logger *slog.Logger) (domain.Report, error) {
	if err := validate(target, requests, concurrency, client, logger); err != nil {
		return domain.Report{}, err
	}

	report := domain.Report{
		Requested:   requests,
		StatusCodes: make(map[int]int),
		Url:         target,
	}
	jobs := make(chan int)
	workerCount := min(concurrency, requests)
	results := make(chan requestResult, workerCount)
	var workers sync.WaitGroup

	startedAt := time.Now()
	for workerID := 0; workerID < workerCount; workerID++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for requestID := range jobs {
				results <- performRequest(requestID, target, client, logger)
			}
		}()
	}

	go func() {
		for requestID := 1; requestID <= requests; requestID++ {
			jobs <- requestID
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()

	for result := range results {
		report.Completed++
		if result.err != nil {
			report.Failed++
			continue
		}
		report.StatusCodes[result.status]++
		if result.status == 200 {
			report.Status200++
		}
	}
	report.Duration = time.Since(startedAt)

	return report, nil
}

// validate verifica os parâmetros e as dependências necessárias para a execução.
func validate(target string, requests, concurrency int, client HTTPDoer, logger *slog.Logger) error {
	parsedURL, err := url.ParseRequestURI(target)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return fmt.Errorf("URL inválida: informe um endereço HTTP ou HTTPS completo")
	}
	if requests <= 0 {
		return fmt.Errorf("requests deve ser maior que zero")
	}
	if concurrency <= 0 {
		return fmt.Errorf("concurrency deve ser maior que zero")
	}
	if client == nil {
		return fmt.Errorf("cliente HTTP não pode ser nulo")
	}
	if logger == nil {
		return fmt.Errorf("logger não pode ser nulo")
	}
	return nil
}

// performRequest executa uma chamada HTTP, consome seu corpo e registra seu resultado.
func performRequest(requestID int, target string, client HTTPDoer, logger *slog.Logger) requestResult {
	startedAt := time.Now()
	response, err := client.Get(target)
	result := requestResult{
		id:  requestID,
		err: err,
	}
	if err == nil {
		result.status = response.StatusCode
		_, readErr := io.Copy(io.Discard, response.Body)
		closeErr := response.Body.Close()
		if readErr != nil {
			result.err = fmt.Errorf("falha ao ler resposta: %w", readErr)
		} else if closeErr != nil {
			result.err = fmt.Errorf("falha ao fechar resposta: %w", closeErr)
		}
	}
	result.duration = time.Since(startedAt)

	if result.err != nil {
		logger.Error("requisição HTTP concluída com erro",
			"request", result.id,
			"duration", result.duration,
			"error", result.err,
		)
	} else {
		logger.Info("requisição HTTP concluída",
			"request", result.id,
			"status", result.status,
			"duration", result.duration,
		)
	}
	return result
}
