# Rate Limiter como Serviço

Middleware de Rate Limiting de alta performance construído com Go e Redis.

## 🚀 Funcionalidades

- Algoritmo **Sliding Window Log** para limitação de alta precisão
- **Redis** como armazenamento externo — pronto para escala horizontal
- **Clean Architecture** — lógica de domínio totalmente desacoplada da infraestrutura
- **Go idiomático** — interfaces, propagação de contexto e injeção de dependências
- Headers informativos nas respostas (`X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Retry-After`)

## 🏗️ Arquitetura
cmd/server/          → Ponto de entrada da aplicação
internal/
domain/ratelimit/  → Entidades e interfaces (zero dependências externas)
usecase/ratelimit/ → Lógica de negócio (Sliding Window Log)
infra/redis/       → Cliente Redis e implementação do repositório
infra/http/        → Middleware HTTP e handlers
config/            → Configuração via variáveis de ambiente

## ⚙️ Como funciona

Cada requisição é identificada pelo seu endereço IP. O middleware consulta o Redis usando o algoritmo **Sliding Window Log**:

1. Remove os timestamps fora da janela de tempo atual
2. Conta as requisições restantes dentro da janela
3. Se estiver abaixo do limite → permite e registra a requisição
4. Se estiver acima do limite → retorna `429 Too Many Requests`

## 🛠️ Tecnologias

- **Go 1.26**
- **Redis 7** (via `go-redis/v9`)
- **chi** — roteador HTTP leve
- **Docker** — setup local do Redis

## 📦 Rodando localmente

**Pré-requisitos:** Go 1.22+, Docker

```bash
# Inicia o Redis
docker compose up -d

# Inicia o servidor
go run ./cmd/server/main.go
```

## 🔧 Configuração

Toda a configuração é feita via variáveis de ambiente:

| Variável | Padrão | Descrição |
|---|---|---|
| `REDIS_HOST` | `localhost` | Host do Redis |
| `REDIS_PORT` | `6379` | Porta do Redis |
| `REDIS_PASSWORD` | `` | Senha do Redis |
| `REDIS_DB` | `0` | Banco do Redis |
| `RATE_LIMIT_MAX` | `10` | Máximo de requisições por janela |
| `RATE_LIMIT_WINDOW` | `60s` | Janela de tempo |
| `SERVER_PORT` | `8080` | Porta do servidor HTTP |

## 🧪 Testando o rate limit

```bash
# Envia 12 requisições — as últimas devem retornar 429
for ($i=1; $i -le 12; $i++) { curl http://localhost:8080/ping; Write-Host " (req $i)" }
```

Resultado esperado:
- Requisições 1–10 → `200 OK` com `{"message":"Requisição permitida!","status":"ok"}`
- Requisições 11+ → `429 Too Many Requests` com `rate limit exceeded`

## 📁 Estrutura do Projeto

Este projeto segue a convenção do [golang-standards/project-layout](https://github.com/golang-standards/project-layout).

## 📄 Licença

MIT