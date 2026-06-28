# GoExpert - Desafio Client/Server API

## Como rodar o projeto

### Pré-requisito

Ter o Go instalado na máquina.

### 1. Subir o servidor

Em um terminal, entre na pasta do servidor e execute:

```bash
cd DesafioClientServerAPI/Server
go run server.go
```

O servidor ficará disponível em `http://localhost:8080/cotacao`.

### 2. Executar o client

Em outro terminal, entre na pasta do client e execute:

```bash
cd DesafioClientServerAPI/Client
go run client.go
```

### Resultado

O client vai:

- consultar o endpoint do servidor
- exibir a cotação do dólar no terminal
- salvar o valor no arquivo `DesafioClientServerAPI/Client/cotacao.txt`

O server vai:

- buscar a cotação atual
- salvar os dados no banco SQLite em `DesafioClientServerAPI/Server/database.db`
