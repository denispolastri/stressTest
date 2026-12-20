// Package main inicializa a interface de linha de comando do testador de carga.
package main

import (
	"fmt"
	"os"

	"github.com/denispolastri/stresstest/internal/cli"
)

// main executa o comando e encerra o processo com código de erro em caso de falha.
func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
