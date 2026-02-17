# Contribuindo para o IPTU Agent

Obrigado pelo interesse em contribuir! Este documento explica como participar do desenvolvimento.

## Code of Conduct

Este projeto adota um código de conduta respeitoso. Esperamos que todos os contribuidores mantenham um ambiente acolhedor e inclusivo.

## Como Contribuir

### Reportando Bugs

1. Verifique se o bug já não foi reportado nas [Issues](https://github.com/raphaeltorquat0/iptu-agent/issues)
2. Se não encontrar, abra uma nova issue usando o template de bug report
3. Inclua o máximo de detalhes possível

### Sugerindo Features

1. Abra uma issue usando o template de feature request
2. Descreva o problema que a feature resolveria
3. Aguarde feedback antes de começar a implementação

### Pull Requests

1. Fork o repositório
2. Crie uma branch a partir de `main`:
   ```bash
   git checkout -b feature/minha-feature
   ```
3. Faça suas alterações seguindo os padrões do projeto
4. Adicione/atualize testes conforme necessário
5. Certifique-se de que todos os testes passam:
   ```bash
   go test ./... -v
   ```
6. Rode o lint:
   ```bash
   golangci-lint run
   ```
7. Commit usando [Conventional Commits](https://www.conventionalcommits.org/):
   ```bash
   git commit -m "feat: adiciona nova funcionalidade"
   ```
8. Push para seu fork:
   ```bash
   git push origin feature/minha-feature
   ```
9. Abra um Pull Request

## Padrões de Código

### Estrutura

- Siga a arquitetura hexagonal existente
- Domain logic vai em `internal/domain/`
- Adapters externos em `internal/infrastructure/`
- Adapters de entrada em `internal/interfaces/`

### Estilo

- Use `gofmt` para formatação
- Siga as configurações do `.golangci.yml`
- Mantenha funções curtas e focadas
- Prefira composição sobre herança

### Testes

- Cobertura mínima de 80%
- Use table-driven tests
- Mock interfaces, não implementações
- Testes devem ser determinísticos

### Commits

Seguimos [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` nova funcionalidade
- `fix:` correção de bug
- `docs:` documentação
- `test:` testes
- `refactor:` refatoração sem mudança de comportamento
- `chore:` tarefas de manutenção

## Ambiente de Desenvolvimento

```bash
# Clone
git clone https://github.com/raphaeltorquat0/iptu-agent.git
cd iptu-agent

# Dependências
git clone https://github.com/google/adk-go.git ~/adk-go

# Testes
go test ./... -v -cover

# Lint
golangci-lint run

# Build
go build -o iptu-agent ./cmd/agent
```

## Dúvidas?

Abra uma issue com o label `question` ou entre em contato via [LinkedIn](https://linkedin.com/in/raphaeltorquato).

---

Obrigado por contribuir! 🎉
