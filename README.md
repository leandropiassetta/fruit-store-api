# 🍎 Fruit Store API — Go + Clean Architecture

Uma API RESTful completa para uma loja de frutas, desenvolvida em **Go** seguindo princípios de **Clean Architecture / Hexagonal**, com autenticação JWT, cache distribuído via Redis, persistência em PostgreSQL e comunicação assíncrona via Redis Streams.

Além da API principal, há um microserviço consumidor responsável por processar eventos de criação de usuários de forma **completamente desacoplada**.

---

## 📐 Arquitetura

O projeto segue **Clean Architecture / Hexagonal Architecture**, mantendo uma separação clara de responsabilidades e garantindo que as dependências apontam sempre para dentro:

```
fruit-store-api/
├── cmd/
│   ├── api/                 # 🚀 Entrypoint da API HTTP
│   ├── consumer/            # 🔄 Microserviço consumer (eventos)
│   └── seed/                # 🌱 Seed inicial (usuário admin)
├── internal/
│   ├── domain/              # 📦 Entidades e regras de negócio
│   ├── services/            # ⚙️ Casos de uso (application layer)
│   ├── ports/               # 🔌 Interfaces (contracts)
│   ├── adapters/
│   │   ├── repositories/    # 📊 PostgreSQL / Memory
│   │   ├── auth/            # 🔐 JWT
│   │   ├── security/        # 🔒 Hashing (bcrypt)
│   │   └── events/          # 📡 Redis Streams
│   └── api/
│       ├── http/
│       │   ├── handlers/    # 🎯 HTTP Handlers + DTOs
│       │   ├── middleware/  # 🛡️ JWT / Role-based
│       │   └── router.go    # 🗺️ Roteador
├── migrations/              # 📝 Migrations Postgres (API)
├── consumer_migrations/     # 📝 Migrations Postgres (Consumer)
├── docker-compose.yml       # 🐳 Orquestração de serviços
└── go.mod                   # 📦 Dependências

```

### 🏗️ Princípios Aplicados

- ✅ **Dependências apontam para dentro** — Domain nunca conhece HTTP, banco ou Redis
- ✅ **Infraestrutura é detalhe** — Substituível sem mexer no core
- ✅ **Services concentram regras de negócio** — Lógica centralizada
- ✅ **Fácil testabilidade** — Repos em memória para testes
- ✅ **Inversão de controle** — Injeção de dependências via interfaces

---

## 🔐 Autenticação e Autorização

### Autenticação via JWT

- Login retorna token Bearer com expiração
- Token incluído no header `Authorization: Bearer <TOKEN>`
- Validação em middleware antes de cada rota protegida

### Autorização baseada em Roles

| Role | Permissões |
|------|-----------|
| **admin** | ✅ CRUD completo de frutas + gestão de usuários |
| **user** | ✅ Leitura de frutas apenas |

Implementado via middleware `RequireAdmin` que valida role antes de executar handler.

---

## ⚡ Cache com Redis

Cache aplicado estrategicamente no endpoint **GET /fruits**:

- **TTL configurável** — Padrão: 30 segundos
- **Invalidação automática** em operações de escrita:
  - `POST /fruits` (create)
  - `PUT /fruits/{id}` (update)
  - `DELETE /fruits/{id}` (delete)

### Arquitetura do Cache

```
┌─────────────────┐
│   HTTP Request  │
└────────┬────────┘
         │
    ┌────▼──────────┐
    │ Handler       │
    └────┬──────────┘
         │
    ┌────▼──────────────┐
    │ Service           │
    │ (Business Logic)  │ ◄── Cache checked/invalidated here
    └────┬──────────────┘
         │
    ┌────▼──────────────┐
    │ Repository        │
    │ (Data Access)     │
    └─────────────────┘
```

> **Importante:** Cache é tratado no **Service**, não no handler. Assim, cache segue as regras de negócio e pode ser testado isoladamente.

---

## � Respostas JSON Padronizadas

A partir da v1.1.0, todas as respostas HTTP seguem um formato **padronizado** para melhor consistência:

### ✅ Resposta de Sucesso

```json
{
  "data": {
    // ... conteúdo específico da resposta
  }
}
```

**Exemplos:**

- **Login:** `{ "data": { "access_token": "...", "token_type": "Bearer", "expires_in": 3600 } }`
- **Criar usuário:** `{ "data": { "id": "...", "username": "...", "role": "..." } }`
- **Listar frutas:** `{ "data": [ { "id": "...", "name": "...", ... }, ... ] }`

### ❌ Resposta de Erro

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Descrição do erro",
    "details": null
  }
}
```

**Códigos de Erro Padrão:**

| Código | Status HTTP | Descrição |
|--------|-----------|-----------|
| `VALIDATION_ERROR` | 400 | Validação falhou (campo inválido) |
| `UNAUTHORIZED` | 401 | Token inválido ou ausente |
| `FORBIDDEN` | 403 | Permissão insuficiente |
| `NOT_FOUND` | 404 | Recurso não encontrado |
| `CONFLICT` | 409 | Conflito (ex: usuário já existe) |
| `INTERNAL_SERVER_ERROR` | 500 | Erro no servidor |

**Exemplos:**

```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "invalid or expired token"
  }
}
```

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "invalid request parameters",
    "details": { "field": "username" }
  }
}
```

**Implementação:** [internal/httpx/response.go](internal/httpx/response.go)

---

## �📨 Comunicação Assíncrona com Redis Streams

Um dos pontos diferenciais do projeto! Quando um novo usuário é criado, um evento é publicado para processamento assíncrono:

### Por que Redis Streams?

Já temos Redis no projeto, é confiável, oferece consumer groups e não requer infraestrutura extra.

### Fluxo de Eventos

```
┌─────────────────────────────────────────────────────────┐
│ 1. API cria usuário (POST /users)                       │
└────────┬────────────────────────────────────────────────┘
         │
┌────────▼────────────────────────────────────────────────┐
│ 2. UserService publica evento em "stream:user.created"  │
│    Payload: { user_id, username, role }                │
└────────┬────────────────────────────────────────────────┘
         │
    ┌────▼─────────────────────────────────┐
    │ Redis Streams                        │
    │ "stream:user.created" (fila)         │
    └────┬─────────────────────────────────┘
         │
┌────────▼────────────────────────────────────────────────┐
│ 3. Consumer (microserviço) lê via XREADGROUP           │
│    Consumer Group: "user-audit-group"                   │
└────────┬────────────────────────────────────────────────┘
         │
┌────────▼────────────────────────────────────────────────┐
│ 4. Consumer persiste dados em Postgres separado         │
│    Tabela: user_audit (log de criações)                │
└────────┬────────────────────────────────────────────────┘
         │
┌────────▼────────────────────────────────────────────────┐
│ 5. Consumer faz ACK da mensagem                         │
│    Mensagem removida da fila                            │
└─────────────────────────────────────────────────────────┘
```

### Isolamento Real entre Serviços

- 🗄️ **Banco de dados separado** para o consumer
- 📡 **Comunicação exclusivamente via eventos** (Redis Streams)
- 🔄 **Sem acoplamento** entre API e Consumer
- ✅ **Consumer pode estar offline** sem perder eventos

---

## 🗄️ Banco de Dados

### PostgreSQL com Migrations Versionadas

Dois bancos PostgreSQL separados:

1. **API Database** — Usuários e frutas
   - Migrations: `migrations/`
   - Tabelas: `users`, `fruits`

2. **Consumer Database** — Audit log de usuários
   - Migrations: `consumer_migrations/`
   - Tabelas: `user_audit`

### Seed Idempotente

Script de seed cria automaticamente usuário **admin** (idempotente):
- Username: `admin`
- Password: `admin123`
- Role: `admin`

Executa automaticamente no primeiro start via `docker-compose.yml`.

---

## 🐳 Docker Compose

Todos os serviços sobem com um único comando, sem configuração manual:

```bash
docker compose up --build
```

### Serviços Incluídos

| Serviço | Porta | Descrição |
|---------|-------|-----------|
| **api** | `8080` | API HTTP (Go) |
| **consumer** | — | Microserviço consumer (sem porta) |
| **postgres-api** | `5432` | BD para API |
| **postgres-consumer** | `5433` | BD para Consumer |
| **redis** | `6379` | Cache + Streams |
| **migrate-api** | — | Executa migrations (API) |
| **migrate-consumer** | — | Executa migrations (Consumer) |
| **seed** | — | Cria usuário admin |

---

## 🚀 Como Rodar o Projeto

### Quick Start (Makefile)

```bash
make dev          # Inicia tudo
make test         # Roda testes
make logs         # Mostra logs
make down         # Para tudo
make clean        # Remove containers e volumes
```

Ou execute manualmente:

### 1️⃣ Subir Tudo

```bash
docker compose up --build
```

Aguarde até ver:
```
api_1       | Server listening on :8080
consumer_1  | Connected to Redis, starting consumer...
```

### 2️⃣ Login (Admin)

```bash
curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq
```

Resposta:
```json
{
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 3600
  }
}
```

**Copie o `access_token` para os próximos passos:**
```bash
export TOKEN="seu_token_aqui"
```

### 3️⃣ Criar Usuário (Admin)

```bash
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "bob",
    "password": "password123",
    "role": "user"
  }' | jq
```

Resposta:
```json
{
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "username": "bob",
    "role": "user",
    "created_at": "2026-01-26T10:30:45Z",
    "updated_at": "2026-01-26T10:30:45Z"
  }
}
```

> **Nota:** Evento de criação de usuário foi publicado no Redis Streams. Consumer está processando!

### 4️⃣ Criar Fruta (Admin)

```bash
curl -X POST http://localhost:8080/fruits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "banana",
    "price": 3.50,
    "quantity": 10
  }'
```

> Cache é **invalidado** automaticamente!

### 5️⃣ Listar Frutas (Admin ou User)

```bash
curl http://localhost:8080/fruits \
  -H "Authorization: Bearer $TOKEN" | jq
```

Resposta (com cache):
```json
{
  "data": [
    {
      "id": "a1b2c3d4-e5f6-4g7h-8i9j-0k1l2m3n4o5p",
      "name": "banana",
      "price": 3.50,
      "quantity": 10,
      "created_at": "2026-01-26T10:32:15Z",
      "updated_at": "2026-01-26T10:32:15Z"
    }
  ]
}
```

### 6️⃣ Listar Usuários (Admin)

```bash
curl http://localhost:8080/users \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## 🧪 Exemplos Completos de Testes

### ✅ Teste de Sucesso: Criar Fruta (Admin)

```bash
curl -X POST http://localhost:8080/fruits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "maçã",
    "price": 2.50,
    "quantity": 15
  }' | jq
```

Resposta (201 Created):
```json
{
  "data": {
    "id": "a1b2c3d4-e5f6-4g7h-8i9j-0k1l2m3n4o5p",
    "name": "maçã",
    "price": 2.50,
    "quantity": 15,
    "created_at": "2026-01-26T10:35:00Z",
    "updated_at": "2026-01-26T10:35:00Z"
  }
}
```

### ❌ Teste de Token Inválido (401 Unauthorized)

Usando token expirado ou inválido:

```bash
curl -X GET http://localhost:8080/fruits \
  -H "Authorization: Bearer token_invalido_ou_expirado" \
  -H "Content-Type: application/json"
```

Resposta (401 Unauthorized):
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "invalid or expired token"
  }
}
```

**Sem token nenhum:**

```bash
curl -X GET http://localhost:8080/fruits
```

Resposta (401 Unauthorized):
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "missing authorization header"
  }
}
```

### ❌ Teste de Falha de Autorização (403 Forbidden)

Usuário comum tentando criar fruta (requer admin):

```bash
# Primeiro, criar um usuário comum
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "password": "password123",
    "role": "user"
  }' | jq

# Fazer login como usuário comum
USER_TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"password123"}' | jq -r '.access_token')

# Tentar criar fruta (vai falhar com 403)
curl -X POST http://localhost:8080/fruits \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "laranja",
    "price": 1.50,
    "quantity": 20
  }'
```

Resposta (403 Forbidden):
```json
{
  "error": {
    "code": "FORBIDDEN",
    "message": "insufficient permissions for this operation"
  }
}
```

### ✏️ Teste de Atualização (Update)

```bash
# Primeiro, obter o ID de uma fruta existente
FRUIT_ID=$(curl -s http://localhost:8080/fruits \
  -H "Authorization: Bearer $TOKEN" | jq -r '.[0].id')

# Atualizar a fruta
curl -X PUT http://localhost:8080/fruits/$FRUIT_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "maçã verde",
    "price": 2.75,
    "quantity": 20
  }' | jq
```

Resposta (200 OK):
```json
{
  "data": {
    "id": "a1b2c3d4-e5f6-4g7h-8i9j-0k1l2m3n4o5p",
    "name": "maçã verde",
    "price": 2.75,
    "quantity": 20,
    "created_at": "2026-01-26T10:35:00Z",
    "updated_at": "2026-01-26T11:00:00Z"
  }
}
```

> **Importante:** Cache é **invalidado** automaticamente após UPDATE.

### 🗑️ Teste de Deleção (Delete)

```bash
# Deletar uma fruta
curl -X DELETE http://localhost:8080/fruits/$FRUIT_ID \
  -H "Authorization: Bearer $TOKEN"
```

Resposta (204 No Content):
```
(sem corpo de resposta)
```

**Verificar se foi deletada:**

```bash
curl http://localhost:8080/fruits/$FRUIT_ID \
  -H "Authorization: Bearer $TOKEN"
```

Resposta (404 Not Found):
```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "fruit not found"
  }
}
```

> **Importante:** Cache é **invalidado** automaticamente após DELETE.

### 🚫 Teste: Atualizar/Deletar sem Permissão (403 Forbidden)

```bash
# Como usuário comum, tentar atualizar fruta
curl -X PUT http://localhost:8080/fruits/$FRUIT_ID \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "nova",
    "price": 5.00,
    "quantity": 30
  }'
```

Resposta (403 Forbidden):
```json
{
  "error": {
    "code": "FORBIDDEN",
    "message": "insufficient permissions for this operation"
  }
}
```

```bash
# Como usuário comum, tentar deletar fruta
curl -X DELETE http://localhost:8080/fruits/$FRUIT_ID \
  -H "Authorization: Bearer $USER_TOKEN"
```

Resposta (403 Forbidden):
```json
{
  "error": {
    "code": "FORBIDDEN",
    "message": "insufficient permissions for this operation"
  }
}
```

---

## 🧪 Testes

Services são testados com repositório em memória, garantindo:

- ✅ Testes rápidos
- ✅ Sem dependência de BD real
- ✅ Sem efeitos colaterais

Exemplo:
```bash
go test ./internal/services -v
```

Resultado esperado:
```
=== RUN   TestUserServiceCreate
--- PASS: TestUserServiceCreate (0.05s)
=== RUN   TestFruitServiceList
--- PASS: TestFruitServiceList (0.10s)
ok      fruit-store-api/internal/services       0.15s
```

---

## 🔄 Testes do Consumer (Eventos e Auditoria)

### 📡 Verificar Stream de Eventos

Após criar um novo usuário, um evento é publicado no Redis Streams. Verifique:

**Listar eventos no stream:**

```bash
docker exec -it redis redis-cli XLEN stream:user.created
```

Resultado (número de eventos):
```
(integer) 3
```

**Ver últimos 5 eventos com detalhes:**

```bash
docker exec -it redis redis-cli XREVRANGE stream:user.created + COUNT 5
```

Resultado:
```
1) 1) "1674820445000-0"
   2) 1) "user_id"
      2) "f47ac10b-58cc-4372-a567-0e02b2c3d479"
      3) "username"
      4) "bob"
      5) "role"
      6) "user"

2) 1) "1674820440000-0"
   2) 1) "user_id"
      2) "abc12def-ghij-klmn-opqr-stuv12wx34yz"
      3) "username"
      4) "alice"
      5) "role"
      6) "user"
```

**Monitorar stream em tempo real:**

```bash
docker exec -it redis redis-cli XREAD BLOCK 0 STREAMS stream:user.created $
```

(Crie um novo usuário em outro terminal para ver o evento chegar)

### 📊 Verificar Auditoria Populada (user_audit)

O consumer processa eventos e persiste na tabela `user_audit` do banco separado:

**Listar todos os registros auditados:**

```bash
docker exec -it postgres-consumer psql -U audit_user -d user_audit -c "SELECT * FROM user_audit ORDER BY created_at DESC;"
```

Resultado:
```
                  id                  | user_id                              |  username  | role |           created_at
--------------------------------------+--------------------------------------+------------+------+-------------------------------
 a1b2c3d4-e5f6-4g7h-8i9j-0k1l2m3n4o5p | f47ac10b-58cc-4372-a567-0e02b2c3d479 | bob        | user | 2026-01-26 10:30:45.123456
 b2c3d4e5-f6g7-4h8i-9j0k-1l2m3n4o5p6q | abc12def-ghij-klmn-opqr-stuv12wx34yz | alice      | user | 2026-01-26 10:28:30.654321
 (2 rows)
```

**Contar total de usuários auditados:**

```bash
docker exec -it postgres-consumer psql -U audit_user -d user_audit -c "SELECT COUNT(*) FROM user_audit;"
```

Resultado:
```
 count
-------
     2
(1 row)
```

**Filtrar por role:**

```bash
docker exec -it postgres-consumer psql -U audit_user -d user_audit -c "SELECT username, role, created_at FROM user_audit WHERE role = 'admin' ORDER BY created_at DESC;"
```

### 🔗 Verificar Consumer Group

O consumer usa XREADGROUP com um consumer group para garantir que mensagens não sejam perdidas:

**Listar consumer groups:**

```bash
docker exec -it redis redis-cli XINFO GROUPS stream:user.created
```

Resultado:
```
1)  1) "name"
    2) "user-audit-group"
    3) "consumers"
    4) (integer) 1
    5) "pending"
    6) (integer) 0
    7) "last-delivered-id"
    8) "1674820445000-0"
```

**Verificar pendências (mensagens não confirmadas):**

```bash
docker exec -it redis redis-cli XPENDING stream:user.created user-audit-group
```

Se retornar 0, significa que todas as mensagens foram processadas com sucesso.

### ⚠️ Dead Letter Queue (DLQ) - Mensagens Falhadas

Se a API ou o consumer falharem, as mensagens podem não ser processadas. Para capturar esses casos:

**Monitorar logs do consumer:**

```bash
docker compose logs -f consumer
```

Procure por mensagens de erro como:
```
[ERROR] Failed to process user event: {id: "...", error: "connection refused"}
```

**Estratégia de DLQ (recomendação):**

Mesmo sem implementação de DLQ formal, o Redis Streams oferece:
- ✅ **Persistência:** Mensagens não são perdidas se consumer cair
- ✅ **Reconsumption:** Consumer lê desde última ID confirmada
- ✅ **Timeout:** Se consumer não confirmay (ACK) em tempo, mensagem fica pendente

**Para implementar DLQ robusto, considere:**

```bash
# Mover mensagens problemáticas manualmente para DLQ
docker exec -it redis redis-cli XADD stream:user.created.dlq "*" error "failed to process" original_id "1674820445000-0"

# Listar mensagens na DLQ
docker exec -it redis redis-cli XRANGE stream:user.created.dlq - +
```

### 📈 Teste Completo: Create User → Event → Auditoria

```bash
# 1. Contar eventos antes
BEFORE=$(docker exec -it redis redis-cli XLEN stream:user.created)
echo "Eventos antes: $BEFORE"

# 2. Contar auditoria antes
docker exec -it postgres-consumer psql -U consumer_user -d consumer_audit -c "SELECT COUNT(*) FROM user_audit;"

# 3. Criar novo usuário
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "test123",
    "role": "user"
  }' | jq

# 4. Aguardar um pouco para consumer processar
sleep 2

# 5. Contar eventos depois
AFTER=$(docker exec -it redis redis-cli XLEN stream:user.created)
echo "Eventos depois: $AFTER"

# 6. Verificar nova auditoria
docker exec -it postgres-consumer psql -U consumer_user -d consumer_audit -c "SELECT * FROM user_audit ORDER BY created_at DESC LIMIT 1;"
```

Resultado esperado:
- Eventos incrementaram em 1
- Novo registro apareceu em user_audit
- Timestamps combinam

---

## 🧠 Decisões Técnicas Importantes

### 1. Redis Streams ao invés de Pub/Sub

- ✅ **Persistência:** Mensagens não são perdidas se consumer estiver offline
- ✅ **Consumer Groups:** Melhor controle de distribuição
- ✅ **Simplicidade:** Menos complexo que RabbitMQ

### 2. Cache no Service, não no Handler

```go
// ✅ BOM - Cache é regra de negócio
func (s *FruitService) List(ctx context.Context) ([]Fruit, error) {
    // Tenta pegar do cache
    if fruits := s.cache.Get(ctx, "fruits"); fruits != nil {
        return fruits, nil
    }
    // Busca no repositório
    fruits := s.repo.List(ctx)
    // Cacheia
    s.cache.Set(ctx, "fruits", fruits)
    return fruits
}

// ❌ RUIM - Handler não deve conhecer cache
func (h *FruitHandler) List(w http.ResponseWriter, r *http.Request) {
    cached := redis.Get("cache:fruits")
    // ...
}
```

### 3. PostgreSQL Separado no Consumer

- 🔄 **Isolamento real:** Consumer tem seu próprio BD
- 📊 **Escalabilidade:** Consumer pode ser replicado
- 🛡️ **Resiliência:** Falha do consumer não afeta API
- 🔍 **Auditoria:** Logs separados e rastreáveis

### 4. Migrations Versionadas

```bash
migrations/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_fruits_table.up.sql
└── 000002_create_fruits_table.down.sql
```

Vantagens:
- 📝 Histórico completo de mudanças
- ↩️ Rollback seguro
- 📦 Reprodutível em qualquer ambiente

### 5. Functional Options Pattern

```go
// Clean, flexível e tipo-seguro
service := NewFruitService(
    WithFruitRepo(repo),
    WithFruitCache(cache),
    WithFruitListTTL(30 * time.Second),
)
```

---

## 📊 Endpoints da API

### Autenticação

| Método | Endpoint | Auth | Descrição |
|--------|----------|------|-----------|
| `POST` | `/auth/login` | ❌ | Login com username/password |

### Usuários (Admin only)

| Método | Endpoint | Auth | Descrição |
|--------|----------|------|-----------|
| `POST` | `/users` | ✅ | Criar novo usuário |
| `GET` | `/users` | ✅ | Listar todos os usuários |

### Frutas

| Método | Endpoint | Auth | Role | Descrição |
|--------|----------|------|------|-----------|
| `POST` | `/fruits` | ✅ | Admin | Criar fruta |
| `GET` | `/fruits` | ✅ | Admin/User | Listar frutas (cached) |
| `GET` | `/fruits/{id}` | ✅ | Admin/User | Obter fruta por ID |
| `PUT` | `/fruits/{id}` | ✅ | Admin | Atualizar fruta |
| `DELETE` | `/fruits/{id}` | ✅ | Admin | Deletar fruta |

### Health Check

| Método | Endpoint | Auth | Descrição |
|--------|----------|------|-----------|
| `GET` | `/health` | ❌ | Status da API |

---

## 🔍 Monitoring e Logs

### Consumer

```bash
# Ver logs do consumer
docker compose logs -f consumer

# Verificar fila de eventos
docker exec -it redis redis-cli XLEN stream:user.created
```

### API

```bash
# Ver logs da API
docker compose logs -f api

# Verificar cache
docker exec -it redis redis-cli GET "cache:fruits:list:v1"
```

### PostgreSQL

```bash
# API Database
docker exec -it postgres-api psql -U fruit_api_user -d fruit_store -c "SELECT * FROM users;"

# Consumer Database
docker exec -it postgres-consumer psql -U consumer_user -d consumer_audit -c "SELECT * FROM user_audit;"
```

---

## 📦 Dependências Principais

```go
github.com/google/uuid       // Geração de IDs
github.com/lib/pq            // Driver PostgreSQL
github.com/redis/go-redis/v9 // Cliente Redis
golang-migrate               // Migrations
// JWT e hashing implementados customizado
```

---

## 🚦 Status e Próximos Passos

### ✅ Implementado

- [x] Clean Architecture / Hexagonal
- [x] Autenticação JWT
- [x] Autorização por Roles
- [x] Cache com Redis
- [x] Redis Streams para eventos
- [x] Microserviço consumer
- [x] Migrations versionadas
- [x] Docker Compose completo
- [x] Seed idempotente
- [x] Respostas JSON padronizadas (httpx package)
- [x] Logging estruturado (slog - Go 1.21 stdlib)

### 🔮 Possíveis Melhorias

- [ ] Coverage de testes 80%+
- [ ] OpenAPI/Swagger docs
- [ ] Rate limiting middleware
- [ ] Tracing distribuído (Jaeger)
- [ ] GraphQL API (alternativa ao REST)

---

## 📄 Licença

MIT

---

## 👨‍💻 Autor

Desenvolvido com ❤️ seguindo princípios de Clean Architecture.

**Perguntas? Sugestões?**  
Abra uma issue! 🚀
