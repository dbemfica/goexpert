package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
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
	db, err := sql.Open("sqlite3", "./database.db")
	if err != nil {
		log.Fatal("Erro ao abrir banco de dados:", err)
	}
	defer db.Close()

	if err := rodarMigration(db); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/cotacao", BuscaCotacaoHandler(db))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Erro ao iniciar servidor HTTP:", err)
	}
}

func BuscaCotacaoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cotacao, err := BuscaCotacao()
		if err != nil {
			log.Println("Erro ao buscar cotação:", err)
			http.Error(w, "Erro ao buscar cotação", http.StatusInternalServerError)
			return
		}

		err = insertCotacao(db, cotacao)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("Tempo limite excedido ao inserir cotação:", err)
				http.Error(w, "Tempo limite excedido ao inserir cotação", http.StatusGatewayTimeout)
				return
			}
			log.Println("Erro ao inserir cotação:", err)
			http.Error(w, "Erro ao inserir cotação", http.StatusInternalServerError)
			return
		}

		result, err := json.Marshal(cotacao)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("Tempo limite excedido ao processar cotação:", err)
				http.Error(w, "Tempo limite excedido ao processar cotação", http.StatusGatewayTimeout)
				return
			}
			log.Println("Erro ao processar cotação:", err)
			http.Error(w, "Erro ao processar cotação", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		w.Write(result)
	}
}

func BuscaCotacao() (*Cotacao, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var cotacao Cotacao
	err = json.Unmarshal(body, &cotacao)
	if err != nil {
		return nil, err
	}
	return &cotacao, nil
}

func rodarMigration(db *sql.DB) error {
	const query = `
		CREATE TABLE IF NOT EXISTS cotacoes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			par TEXT NOT NULL,
			code TEXT NOT NULL,
			codein TEXT NOT NULL,
			name TEXT NOT NULL,
			high REAL NOT NULL,
			low REAL NOT NULL,
			var_bid REAL NOT NULL,
			pct_change REAL NOT NULL,
			bid REAL NOT NULL,
			ask REAL NOT NULL,
			timestamp INTEGER NOT NULL,
			create_date TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func insertCotacao(db *sql.DB, cotacao *Cotacao) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	stmt, err := db.PrepareContext(ctx, "INSERT INTO cotacoes (par, code, codein, name, high, low, var_bid, pct_change, bid, ask, timestamp, create_date) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(
		ctx,
		"USD-BRL",
		cotacao.USDBRL.Code,
		cotacao.USDBRL.Codein,
		cotacao.USDBRL.Name,
		cotacao.USDBRL.High,
		cotacao.USDBRL.Low,
		cotacao.USDBRL.VarBid,
		cotacao.USDBRL.PctChange,
		cotacao.USDBRL.Bid,
		cotacao.USDBRL.Ask,
		cotacao.USDBRL.Timestamp,
		cotacao.USDBRL.CreateDate,
	)
	if err != nil {
		return err
	}
	return nil
}
