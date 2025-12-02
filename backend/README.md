# Backend - Neoway API

API REST em Go para gerenciamento de CPF/CNPJ com validação, CRUD completo, filtros e blocklist.

## 🚀 Tecnologias

- **Go 1.18+** - Linguagem de programação
- **Gin** - Framework web HTTP
- **PostgreSQL 15** - Banco de dados relacional
- **Docker** - Containerização

## 📋 Funcionalidades

- ✅ Validação completa de CPF/CNPJ (dígito verificador)
- ✅ CRUD de documentos
- ✅ Filtros por número e status de blocklist
- ✅ Ordenação por múltiplos campos
- ✅ Paginação
- ✅ Sistema de blocklist
- ✅ Endpoint `/status` com uptime e contador de consultas
- ✅ Sanitização de inputs
- ✅ Prepared statements (proteção SQL Injection)
- ✅ 37 testes unitários

## 🏗️ Arquitetura

```
backend/
├── cmd/
│   └── api/
│       └── main.go              # Ponto de entrada
├── internal/
│   ├── database/
│   │   └── database.go          # Conexão e migrations
│   ├── handlers/
│   │   ├── document_handler.go  # Controllers HTTP
│   │   └── status_handler.go    # Status endpoint
│   ├── models/
│   │   └── document.go          # Estruturas de dados
│   ├── repository/
│   │   └── document_repository.go # Acesso a dados
│   ├── service/
│   │   └── document_service.go  # Lógica de negócio
│   └── validator/
│       ├── cpf_cnpj.go          # Validações
│       └── cpf_cnpj_test.go     # Testes
├── Dockerfile
├── go.mod
├── go.sum
└── .env.example
```

**Padrões utilizados:**
- Clean Architecture
- Repository Pattern
- Service Pattern
- Dependency Injection

## 🔧 Pré-requisitos

### Com Docker
- Docker >= 20.10
- Docker Compose >= 2.0

### Sem Docker
- Go >= 1.18
- PostgreSQL >= 15

## 🚀 Instalação e Execução

### Opção 1: Script de Setup (+ Fácil)

```bash
# Execute o script de setup automático
./setup.sh
```

O script irá:
- Verificar dependências (Docker, Docker Compose)
- Criar arquivo `.env` se não existir
- Iniciar backend + PostgreSQL
- Mostrar informações de acesso

**Acesse:** http://localhost:8080/api/status

### Opção 2: Docker Compose Manual

```bash
# Inicia backend + PostgreSQL
docker-compose up -d

# Ver logs
docker-compose logs -f

# Parar
docker-compose down

# Parar e remover volumes (dados)
docker-compose down -v
```
### Opção 3: Desenvolvimento Local

1. **Instale as dependências:**
```bash
go mod tidy
go mod download
```

2. **Configure o PostgreSQL:**
```bash
# Certifique-se que o PostgreSQL está rodando
# Crie o banco de dados, dentro do docker:
createdb neoway
```

3. **Configure as variáveis de ambiente:**
```bash
cp .env.example .env
# Edite .env com suas configurações
```

4. **Execute o servidor:**
```bash
go run cmd/api/main.go
```

5. **Servidor iniciará em:** http://localhost:8080

## 🧪 Testes

### Executar todos os testes
```bash
go test ./... -v
```

### Ver cobertura
```bash
go test ./... -cover
```

### Executar teste específico
```bash
go test -v ./internal/validator -run TestValidateCPF
```

### Testes incluídos
- Validação de CPF (8 casos)
- Validação de CNPJ (8 casos)
- Validação genérica (7 casos)
- Formatação de documentos (5 casos)
- Funções auxiliares (9 casos)

**Total: 37 casos de teste**

## 🗄️ Banco de Dados

### Schema

```sql
CREATE TABLE documents (
    id SERIAL PRIMARY KEY,
    number VARCHAR(18) UNIQUE NOT NULL,
    blocklisted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_documents_number ON documents(number);
CREATE INDEX idx_documents_blocklisted ON documents(blocklisted);
```

**Nota:** As tabelas são criadas automaticamente na primeira execução que o docker subir.

### Conexão

Configure via variáveis de ambiente no arquivo `.env`:

```env
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=postgres
DATABASE_NAME=neoway
SERVER_PORT=8080
```

## 🔧 Desenvolvimento

### Estrutura de pastas

- `cmd/api/` - Aplicação executável
- `internal/` - Código interno (não importável)
  - `database/` - Conexão e setup do DB
  - `handlers/` - Controllers HTTP
  - `models/` - Estruturas de dados
  - `repository/` - Acesso a dados
  - `service/` - Lógica de negócio
  - `validator/` - Validações e formatação

### Adicionar nova rota

1. Adicione o model em `internal/models/`
2. Crie o repository em `internal/repository/`
3. Crie o service em `internal/service/`
4. Crie o handler em `internal/handlers/`
5. Registre a rota em `cmd/api/main.go`


## 📝 Exemplos de CPF/CNPJ Válidos

### CPF
- 111.444.777-35
- 529.982.247-25

### CNPJ
- 11.222.333/0001-81
- 34.028.316/0001-03

**Nota:** CPFs/CNPJs com todos os dígitos iguais são sempre inválidos.# neoway
