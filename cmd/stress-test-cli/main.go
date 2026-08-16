// Command stress-test-cli runs an HTTP load test against a given URL.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/nivioplima/stress-test-cli/internal/stress"
)

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado (obrigatório)")
	requests := flag.Int("requests", 0, "Número total de requisições a serem realizadas (obrigatório)")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url é obrigatório")
		flag.Usage()
		os.Exit(1)
	}

	result, err := stress.Run(stress.Config{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}

	result.Print(os.Stdout)
}
