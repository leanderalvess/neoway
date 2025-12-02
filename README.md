# Neoway - Desafio Técnico

Sistema completo de gerenciamento de CPF/CNPJ com validação, CRUD, filtros e blocklist.

## 📁 Estrutura do Projeto

```
neoway/
├── backend/          → API REST em Go
├── frontend/         → Interface SPA em Vue.js
└── docker-compose.yml
```

## 🛠️ Tecnologias

- **Backend**: Go 1.18+, Gin, PostgreSQL 15
- **Frontend**: Vue.js 3, TypeScript, Vite
- **Infraestrutura**: Docker, Nginx

## 📚 Documentação

Cada projeto possui sua própria documentação completa:

- **[Backend (Go + PostgreSQL)](backend/README.md)**
  - API REST
  - Validação de CPF/CNPJ
  - Testes unitários

- **[Frontend (Vue.js + TypeScript)](frontend/README.md)**
  - Interface SPA
  - Componentes reativos
  - Responsivo

## 🚀 Quick Start

### Opção 1: Projetos Individuais (com docker)

```bash
# Backend apenas (inclui PostgreSQL)
cd backend
./setup.sh

# Frontend apenas
cd frontend
./setup.sh

# Acesse
# Frontend: http://localhost
# Backend:  http://localhost:8080/api/status
```

#### Comandos Docker
```bash
# Inicie todos os serviços
docker-compose up -d

# Ver logs
docker-compose logs -f

# Parar
docker-compose down
```

### Opção 2: Desenvolvimento Local (sem docker)

```bash
# Backend (Terminal 1)
cd backend
go mod tidy
go mod download

# É necessário rodar o docker com o postgres antes de rodar o código local
go run cmd/api/main.go

# Frontend (Terminal 2)
cd frontend
npm install
npm run dev
```

## 🧪 Testes

```bash
# Backend
cd backend && go test ./... -v

# Com Docker Compose
docker-compose exec backend go test ./... -v
```

## 👨‍💻 Autor

```bash
 -> Leander Vinícius Dias Alves - leanderlvda@gmail.com
 -> Desenvolvido para o teste técnico da Neoway - Pessoa Desenvolvedora de Software (Full Stack)
```