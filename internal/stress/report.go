package stress

import (
	"fmt"
	"io"
	"sort"
)

// Print writes a human-readable report of the load test result to w.
func (r *Result) Print(w io.Writer) {
	fmt.Fprintln(w, "Relatório de Teste de Carga")
	fmt.Fprintln(w, "===========================")
	fmt.Fprintf(w, "URL:                     %s\n", r.URL)
	fmt.Fprintf(w, "Concorrência:            %d\n", r.Concurrency)
	fmt.Fprintf(w, "Tempo total gasto:       %s\n", r.Duration.Round(1000000))
	fmt.Fprintf(w, "Total de requests:       %d\n", r.TotalRequests)
	fmt.Fprintf(w, "Requests com status 200: %d\n", r.StatusCounts[200])

	others := make([]int, 0, len(r.StatusCounts))
	for status := range r.StatusCounts {
		if status != 200 {
			others = append(others, status)
		}
	}
	sort.Ints(others)

	if len(others) > 0 {
		fmt.Fprintln(w, "Distribuição de outros status HTTP:")
		for _, status := range others {
			fmt.Fprintf(w, "  %d: %d\n", status, r.StatusCounts[status])
		}
	} else {
		fmt.Fprintln(w, "Distribuição de outros status HTTP: nenhum")
	}

	if r.Errors > 0 {
		fmt.Fprintf(w, "Erros de conexão/requisição (sem status HTTP): %d\n", r.Errors)
	}
}
