package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/dbemfica/goexpert/desafiomultithreading/internal/service"
	"github.com/dbemfica/goexpert/desafiomultithreading/internal/valueobject"
)

type searchResult struct {
	response *service.CEPResponse
	err      error
}

func main() {
	cepParameter := flag.String("cep", "", "CEP do usuário")
	flag.Parse()
	cep, err := valueobject.NewCEP(*cepParameter)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	results := make(chan searchResult, 2)

	go func() {
		provider := service.NewBrasilApiService()
		response, err := provider.Handle(ctx, cep.Value())
		results <- searchResult{response: response, err: err}
	}()

	go func() {
		provider := service.NewViaCepService()
		response, err := provider.Handle(ctx, cep.Value())
		results <- searchResult{response: response, err: err}
	}()

	var lastErr error
	for range 2 {
		select {
		case result := <-results:
			if result.err == nil {
				printCEP(*result.response)
				return
			}
			lastErr = result.err
		case <-ctx.Done():
			fmt.Println("Tempo limite atingido. Nenhum provedor respondeu a tempo.")
			return
		}
	}

	if lastErr != nil {
		fmt.Fprintln(os.Stderr, "Não foi possível consultar os provedores:", lastErr)
	}
}

func printCEP(data service.CEPResponse) {
	fmt.Println()
	fmt.Println("CEP encontrado")

	fmt.Println()

	fmt.Printf("%-14s %s\n", "Provedor:", valueOrDash(data.Provider))
	fmt.Printf("%-14s %s\n", "CEP:", formatCEP(data.Cep))
	fmt.Printf("%-14s %s\n", "Cidade:", valueOrDash(data.City))
	fmt.Printf("%-14s %s\n", "Estado:", valueOrDash(data.State))
	fmt.Printf("%-14s %s\n", "Bairro:", valueOrDash(data.Neighborhood))
	fmt.Printf("%-14s %s\n", "Logradouro:", valueOrDash(data.Street))
}

func valueOrDash(value string) string {
	if value == "" {
		return "-"
	}

	return value
}

func formatCEP(cep string) string {
	if len(cep) != 8 {
		return cep
	}

	return cep[:5] + "-" + cep[5:]
}
