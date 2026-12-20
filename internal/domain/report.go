// Package domain contém os modelos independentes das regras de negócio.
package domain

import "time"

// Report reúne os resultados consolidados de uma execução de carga.
type Report struct {
	// Requested é a quantidade de requisições solicitada pelo usuário.
	Requested int
	// Completed é a quantidade de requisições efetivamente iniciadas e concluídas.
	Completed int
	// Status200 é a quantidade de respostas HTTP com status 200.
	Status200 int
	// StatusCodes contabiliza as respostas recebidas agrupadas por código HTTP.
	StatusCodes map[int]int
	// Failed é a quantidade de requisições que não receberam uma resposta HTTP.
	Failed int
	// Duration é o tempo decorrido durante a execução completa.
	Duration time.Duration
	// Url é o endereço de destino das requisições.
	Url string
}
