# Apresentação do Projeto: Sistema de Gerenciamento de CPF/CNPJ com Blocklist

## 📋 Índice
1. [Visão Geral do Projeto](#visão-geral)
2. [Arquitetura e Decisões Técnicas](#arquitetura)
3. [Backend (Go)](#backend)
4. [Frontend (Vue 3)](#frontend)
5. [Funcionalidades Implementadas](#funcionalidades)
6. [Desafios e Aprendizados](#desafios)
7. [Demonstração](#demonstração)
8. [Perguntas e Respostas Preparadas](#qa)

---

## 🎯 Visão Geral do Projeto

### Objetivo
Criar um sistema completo de gerenciamento de documentos (CPF/CNPJ) com funcionalidade de blocklist, permitindo:
- Cadastro e validação de CPF/CNPJ
- Listagem com filtros e paginação
- Bloqueio/desbloqueio de documentos
- Exclusão de registros
- Monitoramento de status do sistema

### Por que este projeto?
- **Aprendizado prático de Go**: Primeiro projeto em Go, focando em boas práticas
- **Fullstack completo**: Experiência com backend (Go) e frontend (Vue 3)
- **Problema real**: Gestão de blocklist é comum em sistemas financeiros e de compliance
- **Documentação e testes**: Implementação de Swagger e testes unitários

### Stack Tecnológico

**Backend:**
- Go 1.18
- Gin (framework web)
- PostgreSQL (banco de dados)
- Swagger (documentação API)

**Frontend:**
- Vue 3 (Composition API)
- TypeScript
- Vite
- Atomic Design Pattern

---

## 🏗️ Arquitetura e Decisões Técnicas

### Arquitetura Geral
```
┌─────────────┐      HTTP/REST      ┌─────────────┐
│  Frontend   │ ←─────────────────→ │   Backend   │
│  (Vue 3)    │                     │    (Go)     │
└─────────────┘                     └──────┬──────┘
                                           │
                                           ▼
                                    ┌─────────────┐
                                    │ PostgreSQL  │
                                    └─────────────┘
```

### Backend - Clean Architecture

```
backend/
├── cmd/api/           # Entry point
├── internal/
│   ├── models/        # Domain entities
│   ├── repository/    # Data access layer
│   ├── service/       # Business logic
│   ├── handlers/      # HTTP handlers (controllers)
│   ├── database/      # DB connection
│   └── validator/     # CPF/CNPJ validation
└── docs/              # Swagger documentation
```

**Por que Clean Architecture?**
- ✅ Separação de responsabilidades
- ✅ Testabilidade (cada camada pode ser testada isoladamente)
- ✅ Manutenibilidade
- ✅ Independência de frameworks

### Frontend - Atomic Design

```
frontend/src/
├── components/
│   ├── atoms/         # Componentes básicos (Button, Input)
│   ├── molecules/     # Combinações de atoms (FormField, Card)
│   └── organisms/     # Componentes complexos (DocumentTable, DocumentForm)
├── composables/       # Lógica reutilizável
└── types/             # TypeScript types
```

**Por que Atomic Design?**
- ✅ Componentes reutilizáveis
- ✅ Escalabilidade
- ✅ Consistência visual
- ✅ Facilita manutenção

---

## 🔧 Backend (Go)

### Por que Go?
1. **Performance**: Compilado, concorrente, eficiente
2. **Simplicidade**: Sintaxe clara e objetiva
3. **Ecossistema**: Bibliotecas maduras para web APIs
4. **Mercado**: Alta demanda por desenvolvedores Go

### Estrutura de Camadas

#### 1. Models (Domain)
```go
type Document struct {
    ID          int       `json:"id"`
    Number      string    `json:"number"`
    Blocklisted bool      `json:"blocklisted"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```
**Decisão**: Struct simples, JSON tags para serialização automática

#### 2. Repository (Data Access)
```go
type DocumentRepository struct {
    db *sql.DB
}

func (r *DocumentRepository) Create(doc *models.Document) error {
    query := `INSERT INTO documents (number, blocklisted) VALUES ($1, $2) RETURNING id`
    return r.db.QueryRow(query, doc.Number, doc.Blocklisted).Scan(&doc.ID)
}
```
**Decisão**:
- SQL puro (sem ORM) para controle total
- Prepared statements para segurança (SQL injection)
- Transações onde necessário

#### 3. Service (Business Logic)
```go
func (s *DocumentService) CreateDocument(req *models.CreateDocumentRequest) (*models.Document, error) {
    // Validação de CPF/CNPJ
    if !validator.IsValidCPFOrCNPJ(req.Number) {
        return nil, errors.New("invalid CPF/CNPJ")
    }
    // Lógica de negócio...
}
```
**Decisão**:
- Validações centralizadas
- Regras de negócio isoladas
- Fácil de testar

#### 4. Handlers (HTTP)
```go
func (h *DocumentHandler) Create(c *gin.Context) {
    var req models.CreateDocumentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }
    // Chama service...
}
```
**Decisão**:
- Gin framework (rápido, popular)
- Validação de input
- Tratamento de erros consistente

### Funcionalidades Técnicas

#### 1. Validação de CPF/CNPJ
```go
func IsValidCPF(cpf string) bool {
    // Remove formatação
    cpf = regexp.MustCompile(`\D`).ReplaceAllString(cpf, "")

    // Verifica tamanho
    if len(cpf) != 11 { return false }

    // Valida dígitos verificadores
    // Algoritmo oficial da Receita Federal
    // ...
}
```
**Implementação**: Algoritmo oficial com validação de dígitos verificadores

#### 2. Paginação e Filtros
```sql
SELECT * FROM documents
WHERE ($1 = '' OR number LIKE $1)
  AND ($2 IS NULL OR blocklisted = $2)
ORDER BY %s %s
LIMIT $3 OFFSET $4
```
**Features**:
- Busca por número
- Filtro por status (bloqueado/não bloqueado)
- Ordenação dinâmica
- Paginação eficiente

#### 3. Swagger Documentation
```go
// @title Neoway API
// @version 1.0
// @description API para gerenciamento de CPF/CNPJ com blocklist
// @host localhost:8080
// @BasePath /api

// @Summary Criar novo documento
// @Tags documents
// @Accept json
// @Produce json
// @Param document body models.CreateDocumentRequest true "Dados"
// @Success 201 {object} models.Document
// @Router /documents [post]
```
**Benefícios**:
- Documentação automática
- Teste interativo de endpoints
- Facilita integração

#### 4. CORS e Segurança
```go
router.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"http://localhost:5173"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
    AllowHeaders:     []string{"Content-Type"},
    AllowCredentials: true,
}))
```

### Testes Unitários
```go
func TestIsValidCPF(t *testing.T) {
    tests := []struct {
        cpf      string
        expected bool
    }{
        {"12345678909", true},
        {"00000000000", false},
        {"123", false},
    }

    for _, tt := range tests {
        result := IsValidCPF(tt.cpf)
        assert.Equal(t, tt.expected, result)
    }
}
```
**Cobertura**: Validadores e camada de serviço

---

## 🎨 Frontend (Vue 3)

### Por que Vue 3 + Composition API?
1. **Moderno**: Composition API oferece melhor organização
2. **TypeScript**: Type safety em todo código
3. **Performance**: Virtual DOM otimizado
4. **Developer Experience**: Tooling excelente (Vite, DevTools)

### Atomic Design na Prática

#### Atoms (Componentes Base)
```vue
<!-- BaseButton.vue -->
<button
  :class="['btn', `btn-${variant}`]"
  :disabled="loading || disabled"
>
  <slot />
</button>
```
**Características**:
- Reutilizáveis
- Props tipadas (TypeScript)
- Acessíveis
- Consistentes

#### Molecules (Combinações)
```vue
<!-- FormField.vue -->
<div class="form-field">
  <BaseLabel :for="id" :required="required">{{ label }}</BaseLabel>
  <slot />
  <span v-if="error" class="error">{{ error }}</span>
</div>
```

#### Organisms (Complexos)
```vue
<!-- DocumentTable.vue -->
<Card title="Documentos">
  <DocumentFilters @search="handleSearch" />
  <table>
    <!-- Tabela com dados -->
  </table>
  <Pagination />
</Card>
```

### Composables (Lógica Reutilizável)

```typescript
// useDocuments.ts
export function useDocuments() {
  const documents = ref<Document[]>([])
  const loading = ref(false)
  const filters = ref<Filters>({...})

  const fetchDocuments = async () => {
    loading.value = true
    const response = await documentApi.list(filters.value)
    documents.value = response.documents
    loading.value = false
  }

  return {
    documents,
    loading,
    filters,
    fetchDocuments
  }
}
```
**Benefícios**:
- Lógica separada da UI
- Reutilizável
- Testável
- Reativa

### Features do Frontend

#### 1. Validação de CPF/CNPJ no Cliente
```typescript
const isCpfValid = (cpf: string): boolean => {
  const cleaned = cpf.replace(/\D/g, '')
  if (cleaned.length !== 11) return false
  // Algoritmo de validação...
}
```
**Por quê?**: Feedback imediato ao usuário antes de enviar request

#### 2. Sistema de Tabs
```vue
<TabBar v-model="activeTab" :tabs="tabs" />
<TabPanel :is-active="activeTab === 'home'">
  <StatusSection />
</TabPanel>
```
**UX**: Navegação clara entre funcionalidades

#### 3. Filtros e Busca
- Busca por número (com debounce)
- Filtro por status (todos/bloqueados/ativos)
- Ordenação por qualquer campo
- Paginação

#### 4. Feedback Visual
- Loading states
- Success/error messages
- Modals de confirmação
- Debug panels (desenvolvimento)

---

## ⚡ Funcionalidades Implementadas

### 1. CRUD Completo de Documentos
- ✅ Criar CPF/CNPJ
- ✅ Listar com paginação
- ✅ Buscar por ID
- ✅ Atualizar (blocklist)
- ✅ Deletar

### 2. Sistema de Blocklist
- ✅ Bloquear documento
- ✅ Desbloquear documento
- ✅ Filtrar por status
- ✅ Contador de bloqueados no status

### 3. Validação
- ✅ Validação de CPF (algoritmo oficial)
- ✅ Validação de CNPJ (algoritmo oficial)
- ✅ Frontend e backend
- ✅ Feedback de erros claro

### 4. Busca e Filtros
- ✅ Busca por número (parcial)
- ✅ Filtro por blocklist status
- ✅ Ordenação por qualquer campo
- ✅ Direção de ordenação (ASC/DESC)
- ✅ Paginação eficiente

### 5. Monitoramento
- ✅ Status do sistema
- ✅ Uptime
- ✅ Contador de queries
- ✅ Estatísticas de documentos

### 6. Documentação
- ✅ Swagger UI interativo
- ✅ README detalhado
- ✅ Comentários no código
- ✅ Architecture docs

### 7. Testes
- ✅ Testes unitários (validators)
- ✅ Cobertura de código
- ✅ Table-driven tests

---

## 🎓 Desafios e Aprendizados

### Desafio 1: Primeiro Projeto em Go
**Problema**: Sintaxe e padrões diferentes de linguagens que conhecia

**Solução**:
- Estudei documentação oficial
- Segui convenções da comunidade Go
- Implementei Clean Architecture
- Foquei em simplicidade

**Aprendizado**:
- Error handling explícito é melhor
- Interfaces pequenas são poderosas
- Composição > Herança
- Simplicidade é chave

### Desafio 2: Validação de CPF/CNPJ
**Problema**: Algoritmo complexo com dígitos verificadores

**Solução**:
- Pesquisei algoritmo oficial
- Implementei com testes
- Validação no frontend E backend
- Feedback claro de erros

**Aprendizado**:
- Importância de testes para validações complexas
- Validação em múltiplas camadas aumenta segurança

### Desafio 3: Atomic Design Pattern
**Problema**: Organizar componentes Vue de forma escalável

**Solução**:
- Implementei hierarquia clara (atoms → molecules → organisms)
- Composables para lógica reutilizável
- TypeScript para type safety
- Documentação de componentes

**Aprendizado**:
- Design systems facilitam manutenção
- Componentes pequenos são mais testáveis
- Props tipadas previnem bugs

### Desafio 4: Estado e Sincronização
**Problema**: Manter frontend sincronizado com backend após operações

**Solução**:
- Refs para estado local
- Refresh após mutations
- Callbacks para atualização
- Permanência na tab ativa

**Aprendizado**:
- Estado local vs global
- Importância de UX consistente

---

## 🚀 Demonstração

### 1. Iniciar Backend
```bash
cd backend
go run cmd/api/main.go
# Servidor rodando em http://localhost:8080
```

### 2. Iniciar Frontend
```bash
cd frontend
npm run dev
# App rodando em http://localhost:5173
```

### 3. Swagger UI
```
http://localhost:8080/swagger/index.html
```

### Fluxo de Demonstração

#### Parte 1: Status e Monitoramento
1. Acessar frontend
2. Mostrar tab "Status"
3. Explicar métricas (uptime, queries, documentos)

#### Parte 2: Cadastro
1. Ir para tab "Adicionar"
2. Testar CPF inválido → Mostrar validação
3. Cadastrar CPF válido: `12345678909`
4. Mostrar redirecionamento automático para lista

#### Parte 3: Listagem e Filtros
1. Tab "Documentos"
2. Mostrar lista paginada
3. Testar busca por número
4. Testar filtro por blocklist
5. Testar ordenação
6. Testar paginação

#### Parte 4: Operações
1. Bloquear um documento
2. Mostrar que permanece na tab
3. Filtrar apenas bloqueados
4. Desbloquear documento
5. Deletar documento (com modal de confirmação)

#### Parte 5: Swagger
1. Abrir Swagger UI
2. Mostrar documentação automática
3. Testar endpoint POST /documents
4. Mostrar response schemas

---

## ❓ Perguntas e Respostas Preparadas

### Sobre Go

**P: Por que escolheu Go para este projeto?**
R: Go foi escolhido por três razões principais:
1. **Aprendizado**: Queria experiência prática com Go para expandir meu conhecimento
2. **Performance**: Go é compilado e eficiente, ideal para APIs
3. **Simplicidade**: Sintaxe clara facilita manutenção e é ótimo para primeiro projeto

**P: Qual foi o maior desafio trabalhando com Go pela primeira vez?**
R: O maior desafio foi se adaptar ao error handling explícito. Em outras linguagens uso try/catch, mas em Go cada erro deve ser tratado explicitamente. No início parecia verboso, mas depois percebi que torna o código mais previsível e fácil de debugar.

**P: Por que não usou um ORM?**
R: Decidi usar SQL puro por alguns motivos:
1. **Aprendizado**: Queria entender bem o banco de dados
2. **Controle**: SQL puro dá controle total sobre queries
3. **Performance**: Sem overhead de ORM
4. **Simplicidade**: Projeto pequeno não justifica complexidade de ORM

**P: Como garantiu a segurança contra SQL Injection?**
R: Usei prepared statements com placeholders ($1, $2, etc) em todas as queries. O driver PostgreSQL faz o escape automático dos parâmetros. Exemplo:
```go
query := "SELECT * FROM documents WHERE number = $1"
db.QueryRow(query, userInput)
```

### Sobre Arquitetura

**P: Por que Clean Architecture?**
R: Clean Architecture traz:
1. **Testabilidade**: Cada camada pode ser testada isoladamente
2. **Manutenção**: Mudanças em uma camada não afetam outras
3. **Clareza**: Responsabilidades bem definidas
4. **Escalabilidade**: Fácil adicionar features

**P: Explique o fluxo de uma requisição**
R:
1. **Handler** recebe HTTP request e valida input
2. **Service** aplica regras de negócio e validações
3. **Repository** faz operações no banco de dados
4. Response retorna pela mesma chain

**P: Por que separou em tantas camadas? Não é over-engineering?**
R: Para este projeto pequeno, poderia parecer, mas:
1. É prática de mercado para projetos reais
2. Demonstra conhecimento de design patterns
3. Facilita crescimento futuro
4. Cada camada tem testes específicos

### Sobre Frontend

**P: Por que Vue 3 em vez de React?**
R: Vue 3 oferece:
1. **Composition API**: Similar a React Hooks, mas mais flexível
2. **TypeScript**: Excelente suporte
3. **Performance**: Virtual DOM otimizado
4. **Developer Experience**: Vite é extremamente rápido

**P: O que é Atomic Design?**
R: É uma metodologia que organiza componentes em hierarquia:
- **Atoms**: Componentes básicos (Button, Input)
- **Molecules**: Combinação de atoms (FormField)
- **Organisms**: Componentes complexos (DocumentTable)
- **Templates**: Layout pages
- **Pages**: Instâncias específicas

Benefícios: reutilização, consistência, escalabilidade.

**P: Por que Composition API em vez de Options API?**
R: Composition API oferece:
1. **Organização**: Lógica agrupada por funcionalidade
2. **Reutilização**: Composables são facilmente compartilhados
3. **TypeScript**: Inferência de tipos melhor
4. **Flexibilidade**: Mais controle sobre reatividade

**P: Como funciona a validação de CPF/CNPJ no frontend?**
R: Implementei o mesmo algoritmo do backend:
1. Remove formatação
2. Verifica tamanho (11 para CPF, 14 para CNPJ)
3. Rejeita números repetidos (111.111.111-11)
4. Valida dígitos verificadores usando algoritmo oficial

Isso dá feedback imediato ao usuário antes de enviar para o servidor.

### Sobre Funcionalidades

**P: Como funciona o sistema de blocklist?**
R: Cada documento tem um campo booleano `blocklisted`:
- `true`: Documento está bloqueado
- `false`: Documento está ativo

Operações:
- Bloquear: `UPDATE documents SET blocklisted = true WHERE id = ?`
- Desbloquear: `UPDATE documents SET blocklisted = false WHERE id = ?`
- Filtrar: `WHERE blocklisted = ?` na query de listagem

**P: Como implementou a paginação?**
R: Backend:
```sql
SELECT * FROM documents
LIMIT page_size OFFSET (page - 1) * page_size
```

Frontend:
- Componente de paginação mostra página atual e total
- Botões anterior/próximo
- Desabilitados quando não aplicável

**P: Por que implementou validação em frontend E backend?**
R: Defesa em camadas:
1. **Frontend**: Feedback imediato, melhor UX
2. **Backend**: Segurança, dados sempre válidos
3. **Princípio**: Never trust the client

**P: Como funciona o contador de queries?**
R: Simples contador in-memory no service:
```go
var queryCount int64

func IncrementQueryCount() {
    atomic.AddInt64(&queryCount, 1)
}
```
Incrementado em cada operação de banco.

### Sobre Testes

**P: Quais testes foram implementados?**
R: Foquei em testes unitários para validadores:
```go
func TestIsValidCPF(t *testing.T) {
    // Table-driven tests com casos válidos e inválidos
}
```

**P: Por que table-driven tests?**
R: É o padrão em Go porque:
1. Fácil adicionar casos
2. Legível
3. DRY (Don't Repeat Yourself)
4. Cobre múltiplos cenários

**P: Qual a cobertura de testes?**
R: ~80% na camada de validadores. Para produção, adicionaria:
- Testes de integração (handlers)
- Testes de repository (com mock DB)
- Testes E2E (Cypress/Playwright)

### Sobre Documentação

**P: O que é Swagger?**
R: Swagger (OpenAPI) é um padrão para documentar APIs REST. Benefícios:
1. **Documentação automática** a partir de anotações no código
2. **UI interativa** para testar endpoints
3. **Client generation**: Gera código cliente automaticamente
4. **Padrão da indústria**: Amplamente usado

**P: Como implementou Swagger?**
R: Usei `swaggo/swag`:
1. Anotações nos handlers
2. `swag init` gera documentação
3. Gin-swagger serve a UI
4. Acesso em `/swagger/index.html`

### Sobre Deploy e Produção

**P: Como faria deploy deste projeto?**
R: Sugiro:

**Backend**:
```dockerfile
FROM golang:1.18 AS builder
WORKDIR /app
COPY . .
RUN go build -o api cmd/api/main.go

FROM alpine:latest
COPY --from=builder /app/api .
CMD ["./api"]
```

**Frontend**:
```dockerfile
FROM node:18 AS builder
WORKDIR /app
COPY . .
RUN npm install && npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
```

**Infraestrutura**:
- Docker Compose para desenvolvimento
- Kubernetes para produção
- PostgreSQL managed (RDS, Cloud SQL)
- CI/CD com GitHub Actions

**P: Quais melhorias faria para produção?**
R:

**Backend**:
1. **Autenticação**: JWT tokens
2. **Rate limiting**: Prevenir abuse
3. **Logging**: Structured logging (Zap, Logrus)
4. **Metrics**: Prometheus + Grafana
5. **Migrations**: golang-migrate
6. **Graceful shutdown**: Signal handling
7. **Health checks**: Liveness/readiness probes
8. **HTTPS**: TLS configuration

**Frontend**:
1. **Error boundary**: Captura erros globais
2. **Analytics**: Track user behavior
3. **i18n**: Internacionalização
4. **PWA**: Service workers, offline support
5. **CDN**: Assets otimizados
6. **Monitoring**: Sentry para errors

**Database**:
1. **Indexes**: Performance
2. **Backup**: Automated backups
3. **Replication**: High availability
4. **Connection pooling**: Melhor performance

**P: Como lidaria com escala?**
R:

**Horizontal Scaling**:
- Múltiplas instâncias do backend (stateless)
- Load balancer (NGINX, AWS ALB)
- Database read replicas

**Caching**:
- Redis para sessões e queries frequentes
- CDN para assets frontend

**Queue System**:
- RabbitMQ/SQS para operações assíncronas
- Workers separados

**Monitoring**:
- Logs centralizados (ELK Stack)
- Metrics (Prometheus/Grafana)
- Alerts (PagerDuty)

### Perguntas Comportamentais

**P: O que você aprendeu neste projeto?**
R:
1. **Go language**: Sintaxe, idioms, boas práticas
2. **Clean Architecture**: Na prática, não só teoria
3. **API Design**: RESTful endpoints, documentação
4. **Frontend moderno**: Vue 3 Composition API
5. **DevOps básico**: Docker, configs
6. **Problem solving**: Debug, otimização

**P: Qual parte foi mais desafiadora?**
R: A validação de CPF/CNPJ. O algoritmo tem várias etapas e casos edge. Precisei:
1. Pesquisar algoritmo oficial
2. Implementar cuidadosamente
3. Criar testes extensivos
4. Validar com CPFs reais

Foi gratificante quando funcionou perfeitamente!

**P: O que mudaria se refizesse?**
R:
1. **TDD desde o início**: Testes antes do código
2. **Migrations**: Para gerenciar schema do banco
3. **Docker Compose**: Ambiente dev completo
4. **CI/CD**: Testes automatizados
5. **Mais testes**: Cobertura maior

**P: Como continuar evoluindo este projeto?**
R: Roadmap:

**Fase 2**:
- Autenticação (JWT)
- Roles e permissões
- Audit log (quem fez o quê)
- Import em massa (CSV)

**Fase 3**:
- API v2 com GraphQL
- Real-time updates (WebSockets)
- Dashboard analytics
- Export de relatórios

**Fase 4**:
- Microservices architecture
- Event-driven (Kafka)
- ML para detecção de fraude

---

## 📊 Métricas do Projeto

### Código
- **Backend**: ~2.000 linhas Go
- **Frontend**: ~1.500 linhas TypeScript/Vue
- **Testes**: ~500 linhas
- **Documentação**: ~1.000 linhas Markdown

### Arquivos
- **Backend**: 15 arquivos Go
- **Frontend**: 25 componentes Vue
- **Config**: 5 arquivos (Docker, package.json, go.mod)
- **Docs**: 5 arquivos markdown

### Features
- ✅ 5 endpoints REST
- ✅ 20+ componentes Vue
- ✅ 3 composables reutilizáveis
- ✅ 10+ testes unitários
- ✅ Swagger completo

---

## 🎬 Conclusão

### Principais Conquistas
1. ✅ **Fullstack completo** do zero
2. ✅ **Primeiro projeto Go** com boas práticas
3. ✅ **Arquitetura limpa** e escalável
4. ✅ **Frontend moderno** com Atomic Design
5. ✅ **Documentação** completa (Swagger + README)
6. ✅ **Testes** unitários
7. ✅ **Validação complexa** (CPF/CNPJ)

### O que demonstra
- Capacidade de aprender novas tecnologias
- Conhecimento de design patterns
- Código limpo e organizado
- Preocupação com UX
- Visão de produto completo
- Documentação e testes

### Próximos Passos
1. Deploy em produção (AWS/GCP)
2. CI/CD pipeline
3. Mais features (auth, roles)
4. Performance testing
5. Load testing

---

## 🔗 Links Úteis

- **Repositório**: [GitHub](link)
- **Swagger**: http://localhost:8080/swagger/index.html
- **Frontend**: http://localhost:5173
- **Backend**: http://localhost:8080

---

**Obrigado!**

*Este projeto foi desenvolvido como portfólio e aprendizado.*
