package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
)

type ViaCepResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Unidade     string `json:"unidade"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Estado      string `json:"estado"`
	Regiao      string `json:"regiao"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type ViaCepService struct {
}

func NewViaCepService() *ViaCepService {
	return &ViaCepService{}
}

func (s *ViaCepService) Handle(ctx context.Context, cepParam string) (*CEPResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://viacep.com.br/ws/"+cepParam+"/json/", nil)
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
	var cep ViaCepResponse
	err = json.Unmarshal(body, &cep)
	if err != nil {
		return nil, err
	}

	cepResponse := &CEPResponse{
		Provider:     "ViaCEP",
		Cep:          cep.Cep,
		State:        cep.Uf,
		City:         cep.Localidade,
		Neighborhood: cep.Bairro,
		Street:       cep.Logradouro,
	}
	return cepResponse, nil
}
