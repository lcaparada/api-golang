![Go](https://img.shields.io/badge/Go-1.24-blue?logo=go)
![Gin](https://img.shields.io/badge/Gin-Framework-red?logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Database-blue?logo=postgresql)

# Exemplo de API REST em Go

Este projeto é uma API RESTful simples para gerenciamento de produtos, construída com Go, Gin e PostgreSQL.

## Funcionalidades

- Listar todos os produtos
- Buscar produto por ID
- Criar produto
- Atualizar produto (PUT)
- Deletar produto

## Tecnologias

- Go (Golang)
- Gin Web Framework
- PostgreSQL (com Docker)
- Docker & Docker Compose

## Como rodar

### Pré-requisitos

- Go 1.24+
- Docker & Docker Compose

### Subindo o banco de dados (PostgreSQL)

Inicie o banco com Docker Compose:

```bash
docker-compose up -d
```

### Rodando a API (local)

```bash
cd cmd
go run main.go
```

A API estará disponível em: [http://localhost:8000](http://localhost:8000)

### Rodando a API (Docker)

Build e execute a imagem da API:

```bash
docker build -t go-api .
docker run -p 8000:8000 go-api
```

## Endpoints da API

| Método | Endpoint             | Descrição               |
| ------ | -------------------- | ----------------------- |
| GET    | /products            | Lista todos os produtos |
| GET    | /products/:productId | Busca produto por ID    |
| POST   | /products            | Cria novo produto       |
| PUT    | /products/:productId | Atualiza produto        |
| DELETE | /products/:productId | Deleta produto          |

## Exemplo de JSON de Produto

```json
{
  "name": "Pizza",
  "price": 100
}
```

## Estrutura do Projeto

```
api-golang/
├── cmd/                # Ponto de entrada da aplicação
├── controllers/        # Handlers/controllers HTTP
├── db/                 # Conexão com banco de dados
├── models/             # Modelos de dados
├── repositories/       # Camada de acesso a dados
├── useCases/           # Lógica de negócio
├── docker-compose.yml  # Configuração Docker Compose
├── Dockerfile          # Configuração Docker build
├── go.mod              # Go modules
```

## Licença

MIT
