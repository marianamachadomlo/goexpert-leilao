# Sistema de Leilões - (Go Expert)

API REST em Go para criação de leilões, registro de lances e **fechamento automático** após tempo configurável.

## Funcionalidades

- Criação e consulta de leilões
- Registro de lances em lote
- Fechamento automático do leilão via goroutine após a duração configurada
- Validação que impede lances em leilões encerrados

## Variáveis de ambiente

Configure o arquivo `cmd/auction/.env`:

| Variável | Descrição | Exemplo |
|----------|-----------|---------|
| `AUCTION_DURATION` | Tempo até o leilão ser fechado automaticamente | `20s` |
| `AUCTION_INTERVAL` | Fallback caso `AUCTION_DURATION` não esteja definida | `20s` |
| `BATCH_INSERT_INTERVAL` | Intervalo entre inserções em lote de lances | `20s` |
| `MAX_BATCH_SIZE` | Tamanho máximo do lote de lances | `4` |
| `MONGODB_URL` | URL de conexão com o MongoDB | `mongodb://admin:admin@mongodb:27017/auctions?authSource=admin` |
| `MONGODB_DB` | Nome do banco de dados | `auctions` |
| `MONGO_INITDB_ROOT_USERNAME` | Usuário root do MongoDB (container) | `admin` |
| `MONGO_INITDB_ROOT_PASSWORD` | Senha root do MongoDB (container) | `admin` |

## Executando com Docker Compose

```bash
docker compose up --build
```

A API ficará disponível em `http://localhost:8080`.

## Testes

Os testes unitários de duração rodam sem dependências externas:

```bash
go test ./internal/infra/database/auction/ -run TestGetAuctionDuration -v
```

O teste de fechamento automático (`TestAuctionAutoClose`) é de integração e requer MongoDB acessível. Com o MongoDB rodando:

```bash
export MONGODB_URL=mongodb://admin:admin@localhost:27017/auctions?authSource=admin
export MONGODB_DB=auctions
go test ./internal/infra/database/auction/ -run TestAuctionAutoClose -v
```

## Endpoints principais

| Método | Rota | Descrição |
|--------|------|-----------|
| `POST` | `/auction` | Cria um leilão (inicia goroutine de fechamento) |
| `GET` | `/auction/:auctionId` | Busca leilão por ID |
| `GET` | `/auction` | Lista leilões com filtros |
| `POST` | `/bid` | Registra lances |
| `GET` | `/bid/:auctionId` | Lista lances de um leilão |
| `GET` | `/auction/winner/:auctionId` | Retorna o lance vencedor |

### Exemplo: criar leilão

```bash
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Notebook",
    "category": "Eletrônicos",
    "description": "Notebook seminovo em ótimo estado",
    "condition": 1
  }'
```

Após o tempo definido em `AUCTION_DURATION`, o status do leilão muda automaticamente para `Completed` (fechado) no banco de dados.
