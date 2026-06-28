package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Cotacao struct {
	USDBRL CotacaoUsdBrl
}

type CotacaoUsdBrl struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Println("Erro ao criar requisição:", err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Tempo limite excedido ao enviar requisição:", err)
			return
		}
		log.Println("Erro ao enviar requisição:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Erro ao ler corpo da resposta:", err)
		return
	}
	var cotacao Cotacao
	err = json.Unmarshal(body, &cotacao)
	if err != nil {
		log.Println("Erro ao unmarshal JSON:", err)
		return
	}

	file, err := os.OpenFile("./cotacao.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("Erro ao abrir arquivo:", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString("Dólar:" + cotacao.USDBRL.Bid + "\n")
	if err != nil {
		log.Println("Erro ao escrever no arquivo:", err)
		return
	}
	log.Printf("Cotação do Dólar: %s\n", cotacao.USDBRL.Bid)
}
