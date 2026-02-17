# IPTU Agent

> AI Agent especializado em dados imobiliários brasileiros, construído com [Google ADK-Go](https://github.com/google/adk-go).

[![CI](https://github.com/raphaeltorquat0/iptu-agent/actions/workflows/ci.yml/badge.svg)](https://github.com/raphaeltorquat0/iptu-agent/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/raphaeltorquat0/iptu-agent)](https://goreportcard.com/report/github.com/raphaeltorquat0/iptu-agent)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

## Visão Geral

O IPTU Agent é um assistente de IA que fornece acesso inteligente a dados de IPTU (Imposto Predial e Territorial Urbano) de cidades brasileiras. Construído sobre o Google ADK-Go, demonstra como criar agentes de IA production-ready com arquitetura hexagonal.

### Features

- **Consulta por Inscrição**: Busca dados completos de um imóvel
- **Busca por Endereço**: Pesquisa imóveis por rua, número e bairro
- **Busca Geoespacial**: Encontra imóveis próximos a uma coordenada
- **Análise de Mercado**: Estatísticas e classificação por bairro
- **Comparador**: Compara múltiplos imóveis lado a lado

## Arquitetura

```
iptu-agent/
├── cmd/agent/              # Entry point
│   ├── main.go             # Bootstrap e DI
│   ├── wire.go             # Factory functions
│   └── instruction.go      # System prompt
├── internal/
│   ├── config/             # Configuração centralizada
│   ├── domain/
│   │   ├── entity/         # Entidades de domínio
│   │   ├── port/           # Interfaces (ports)
│   │   └── service/        # Lógica de negócio
│   ├── infrastructure/
│   │   └── api/            # Cliente HTTP (adapter)
│   └── interfaces/
│       └── tool/           # ADK Tools (adapter)
├── pkg/errors/             # Erros tipados
└── test/                   # Testes de integração
```

**Princípios:**
- Hexagonal Architecture (Ports & Adapters)
- Dependency Injection
- Clean Code / SOLID
- Fail-fast configuration
- Structured logging

## Quick Start

### Requisitos

- Go 1.23+
- Google API Key (Gemini)
- [Google ADK-Go](https://github.com/google/adk-go) clonado localmente

### Instalação

```bash
# Clone o ADK-Go (dependência)
git clone https://github.com/google/adk-go.git ~/adk-go

# Clone este repositório
git clone https://github.com/raphaeltorquat0/iptu-agent.git ~/iptu-agent
cd ~/iptu-agent

# Configure variáveis de ambiente
cp .env.example .env
# Edite .env e adicione sua GOOGLE_API_KEY

# Execute com dados mock
export GOOGLE_API_KEY="sua-chave"
export IPTU_USE_MOCK=true
go run ./cmd/agent --console
```

### Modos de Execução

```bash
# Console interativo
go run ./cmd/agent --console

# Web UI
go run ./cmd/agent --web

# API REST
go run ./cmd/agent --api --port=8080
```

## Variáveis de Ambiente

| Variável | Descrição | Default |
|----------|-----------|---------|
| `GOOGLE_API_KEY` | API key do Gemini (obrigatória) | - |
| `APP_ENV` | Ambiente (development/staging/production) | `development` |
| `IPTU_API_URL` | URL da API de IPTU | `https://api.iptuapi.com.br` |
| `IPTU_API_KEY` | API key do IPTU | - |
| `IPTU_USE_MOCK` | Usar cliente mock | `false` |
| `LOG_LEVEL` | Nível de log (debug/info/warn/error) | `info` |
| `LOG_FORMAT` | Formato de log (json/text) | `json` |
| `HTTP_PORT` | Porta do servidor | `8080` |

Veja [.env.example](.env.example) para lista completa.

## Exemplos de Uso

### Console

```
> Qual o valor venal do imóvel 045.123.0001-5?

O imóvel 045.123.0001-5 possui os seguintes dados:

- **Endereço**: Avenida Paulista, 1500 - Bela Vista
- **Área Construída**: 1.200 m²
- **Valor Venal**: R$ 15.000.000,00
- **Valor IPTU**: R$ 75.000,00
- **Preço/m²**: R$ 12.500,00
- **Tipo**: Comercial

> Compare com 045.123.0002-3 e 045.123.0003-1
```

### API

```bash
curl -X POST http://localhost:8080/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Analise o mercado do bairro Jardins"}'
```

## Desenvolvimento

### Testes

```bash
# Rodar todos os testes
go test ./... -v

# Com cobertura
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Testes específicos
go test ./internal/domain/... -v
```

### Lint

```bash
# Instalar golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Rodar lint
golangci-lint run
```

### Build

```bash
# Build local
go build -o iptu-agent ./cmd/agent

# Build Docker
docker build -t iptu-agent .

# Run Docker
docker run -e GOOGLE_API_KEY=xxx -p 8080:8080 iptu-agent
```

## Deploy

### Google Cloud Run

```bash
# Build e push
gcloud builds submit --tag gcr.io/PROJECT_ID/iptu-agent

# Deploy
gcloud run deploy iptu-agent \
  --image gcr.io/PROJECT_ID/iptu-agent \
  --platform managed \
  --region southamerica-east1 \
  --set-env-vars="GOOGLE_API_KEY=xxx" \
  --allow-unauthenticated
```

### Docker Compose

```yaml
version: '3.8'
services:
  iptu-agent:
    build: .
    ports:
      - "8080:8080"
    environment:
      - GOOGLE_API_KEY=${GOOGLE_API_KEY}
      - IPTU_USE_MOCK=false
      - IPTU_API_KEY=${IPTU_API_KEY}
    restart: unless-stopped
```

## Contribuindo

1. Fork o repositório
2. Crie uma branch (`git checkout -b feature/amazing-feature`)
3. Commit suas mudanças (`git commit -m 'feat: add amazing feature'`)
4. Push para a branch (`git push origin feature/amazing-feature`)
5. Abra um Pull Request

### Padrões

- [Conventional Commits](https://www.conventionalcommits.org/)
- Cobertura mínima de 80%
- Lint sem erros

## Licença

Apache 2.0 - Veja [LICENSE](LICENSE).

---

Desenvolvido por [Raphael Torquato](https://github.com/raphaeltorquat0) | Staff Software Engineer
