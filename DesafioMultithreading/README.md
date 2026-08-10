# Desafio Multithreading

Aplicação em Go que consulta um CEP simultaneamente em dois provedores:

- BrasilAPI
- ViaCEP

O programa dispara as duas requisições em goroutines com um `context.WithTimeout` global de 1 segundo. Ao receber a primeira resposta válida, ele a exibe e cancela a consulta restante. Caso nenhuma API responda em até 1 segundo, uma mensagem de timeout é exibida.

## Requisitos

- Go 1.26.3 ou superior
- Acesso à internet para consultar as APIs externas

## Como executar

A partir da raiz do projeto:

```bash
cd DesafioMultithreading
go run ./cmd/main.go -cep=01001000
```

Também é possível informar o CEP com hífen:

```bash
go run ./cmd/main.go -cep=01001-000
```

## Exemplo de saída

```text
CEP encontrado

Provedor:      ViaCEP
CEP:           01001-000
Cidade:        São Paulo
Estado:        SP
Bairro:        Sé
Logradouro:    Praça da Sé
```

O provedor exibido pode variar a cada execução, pois o resultado depende de qual API responder primeiro.

## Regras do desafio

- Consultar o mesmo CEP nas APIs BrasilAPI e ViaCEP.
- Usar multithreading com goroutines.
- Exibir somente a resposta mais rápida.
- Mostrar qual API enviou a resposta.
- Encerrar a consulta se nenhuma resposta chegar em até 1 segundo.

## Estrutura

```text
.
├── cmd
│   └── main.go
├── internal
│   ├── service
│   │   ├── brasil_api_service.go
│   │   ├── cep_response.go
│   │   └── viacep_service.go
│   └── valueobject
│       └── cep.go
└── go.mod
```

## APIs utilizadas

- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `https://viacep.com.br/ws/{cep}/json/`

## Validação do CEP

O CEP informado deve conter exatamente 8 caracteres numéricos após a remoção do hífen. Exemplos válidos:

- `01001000`
- `01001-000`
