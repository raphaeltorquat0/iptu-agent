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

### Buscar imóveis por endereço

```
> Quero saber o valor de imóveis na Avenida Paulista

Encontrei 3 imóveis na Avenida Paulista:

| Endereço | Área | Valor Venal | R$/m² | Tipo |
|----------|------|-------------|-------|------|
| Av. Paulista, 1500 | 1.200 m² | R$ 15.000.000 | R$ 12.500 | Comercial |
| Av. Paulista, 1000 | 450 m² | R$ 4.500.000 | R$ 10.000 | Comercial |
| Av. Paulista, 2000 | 800 m² | R$ 8.800.000 | R$ 11.000 | Comercial |
```

### Análise de mercado por bairro

```
> Como está o mercado imobiliário nos Jardins?

O bairro Jardins é classificado como região de **alto padrão**:

- **Total de imóveis**: 1.247
- **Valor médio/m²**: R$ 18.500,00
- **Variação**: R$ 8.000 a R$ 45.000/m²
- **Composição**: 72% residencial, 28% comercial

É uma das regiões mais valorizadas de São Paulo, com alta demanda
e valorização constante nos últimos anos.
```

### Busca geoespacial

```
> Encontre imóveis próximos ao Parque Ibirapuera

Encontrei 5 imóveis em um raio de 500m do Parque Ibirapuera:

- Rua Abílio Soares, 750 - R$ 2.800.000 (280 m²)
- Av. República do Líbano, 1200 - R$ 5.200.000 (420 m²)
- Rua Tutóia, 380 - R$ 1.900.000 (180 m²)
...
```

### Comparar imóveis

```
> Compare os imóveis da Rua Oscar Freire com os da Alameda Lorena

Comparativo entre as duas ruas no bairro Jardins:

| Métrica | Oscar Freire | Alameda Lorena |
|---------|--------------|----------------|
| Valor médio/m² | R$ 22.000 | R$ 19.500 |
| Predominância | Comercial (85%) | Misto (60/40) |
| Faixa de valores | R$ 3M - R$ 25M | R$ 1.5M - R$ 12M |

A Oscar Freire apresenta valores 12% superiores, refletindo
sua posição como principal corredor de luxo da região.
```

### API REST

```bash
# Buscar por endereço
curl -X POST http://localhost:8080/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Busque imóveis na Rua Augusta, bairro Consolação"}'

# Análise de mercado
curl -X POST http://localhost:8080/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Qual o valor médio do m² em Pinheiros?"}'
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
