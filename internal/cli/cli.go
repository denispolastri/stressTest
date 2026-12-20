// Package cli contém a interface de linha de comando da aplicação.
package cli

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/denispolastri/stresstest/internal/domain"
	"github.com/denispolastri/stresstest/internal/usecase"
)

// Run interpreta os argumentos, executa o teste e imprime o relatório final.
func Run(args []string, output, errorOutput io.Writer) error {
	flags := flag.NewFlagSet("stresstest", flag.ContinueOnError)
	flags.SetOutput(errorOutput)

	target := flags.String("url", "", "URL HTTP ou HTTPS do serviço a testar")
	requests := flags.Int("requests", 0, "quantidade total de requisições")
	concurrency := flags.Int("concurrency", 0, "quantidade de requisições simultâneas")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("argumentos posicionais não são aceitos")
	}
	if *target == "" {
		return fmt.Errorf("o parâmetro --url é obrigatório")
	}
	if *requests <= 0 {
		return fmt.Errorf("--requests deve ser maior que zero")
	}
	if *concurrency <= 0 {
		return fmt.Errorf("--concurrency deve ser maior que zero")
	}

	logger := slog.New(slog.NewTextHandler(errorOutput, &slog.HandlerOptions{Level: slog.LevelInfo}))
	logger.Info("iniciando teste de carga",
		"url", *target,
		"requests", *requests,
		"concurrency", *concurrency,
	)
	client := &http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: doNotFollowRedirects,
	}
	report, err := usecase.Run(*target, *requests, *concurrency, client, logger)
	if err != nil {
		return err
	}
	printReport(output, report)
	logger.Info("teste de carga finalizado",
		"requests", report.Completed,
		"duration", report.Duration,
	)
	return nil
}

// doNotFollowRedirects retorna a resposta 3xx sem iniciar chamadas HTTP adicionais.
func doNotFollowRedirects(_ *http.Request, _ []*http.Request) error {
	return http.ErrUseLastResponse
}

// printReport apresenta o resumo e os códigos HTTP em ordem crescente.
func printReport(output io.Writer, report domain.Report) {
	numberOfDashes := 115
	fmt.Fprintln(output, strings.Repeat("-", numberOfDashes))
	fmt.Fprintf(output, "Relatório do teste de carga\n")
	fmt.Fprintf(output, "URL acessada: %s\n", report.Url)
	fmt.Fprintf(output, "Tempo total: %s\n", report.Duration.Round(time.Millisecond))
	fmt.Fprintf(output, "Total de requests realizados: %d\n", report.Completed)
	fmt.Fprintf(output, "Requests com status HTTP 200: %d\n", report.Status200)

	statusCodes := make([]int, 0, len(report.StatusCodes))
	for status := range report.StatusCodes {
		if status != http.StatusOK {
			statusCodes = append(statusCodes, status)
		}
	}
	sort.Ints(statusCodes)
	fmt.Fprintln(output, "Distribuição dos demais status HTTP:")
	if len(statusCodes) == 0 {
		fmt.Fprintln(output, "  nenhum")
	}
	for _, status := range statusCodes {
		fmt.Fprintf(output, "  HTTP %d: %d\n", status, report.StatusCodes[status])
	}
	if report.Failed > 0 {
		fmt.Fprintf(output, "Requests sem resposta HTTP: %d\n", report.Failed)
	}
	fmt.Fprintln(output, strings.Repeat("-", numberOfDashes))
}
