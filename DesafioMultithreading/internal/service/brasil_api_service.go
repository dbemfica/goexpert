package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
)

type BrasilApiResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
	Ibge         struct {
		City  string `json:"city"`
		State string `json:"state"`
	} `json:"ibge"`
}

type BrasilApiService struct {
}

func NewBrasilApiService() *BrasilApiService {
	return &BrasilApiService{}
}

func (s *BrasilApiService) Handle(ctx context.Context, cepParam string) (*CEPResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://brasilapi.com.br/api/cep/v1/"+cepParam, nil)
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
	var cep BrasilApiResponse
	err = json.Unmarshal(body, &cep)
	if err != nil {
		return nil, err
	}

	cepResponse := &CEPResponse{
		Provider:     "BrasilAPI",
		Cep:          cep.Cep,
		State:        cep.State,
		City:         cep.City,
		Neighborhood: cep.Neighborhood,
		Street:       cep.Street,
	}
	return cepResponse, nil
}
