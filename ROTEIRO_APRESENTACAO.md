# Roteiro de Apresentação - 15-20 minutos

## 🎯 Estrutura da Apresentação

### 1. Introdução (2 min)
**O que dizer:**
> "Olá! Hoje vou apresentar um sistema fullstack de gerenciamento de CPF/CNPJ com blocklist. Este foi meu primeiro projeto em Go, onde apliquei Clean Architecture no backend e Atomic Design no frontend com Vue 3."

**Slides/Pontos:**
- Seu nome
- Título do projeto
- Stack: Go + PostgreSQL + Vue 3 + TypeScript
- Objetivo: Sistema de gestão de documentos com blocklist

**Dica**: Seja confiante, mesmo sendo primeiro projeto em Go. Isso mostra capacidade de aprender.

---

### 2. Visão Geral do Problema (2 min)

**O que dizer:**
> "O projeto resolve um problema comum em sistemas financeiros: gerenciar documentos e controlá-los através de blocklist. Precisamos cadastrar CPF/CNPJ, validá-los, buscar, bloquear/desbloquear e deletar. Tudo com interface intuitiva e API documentada."

**Mostre:**
- Diagrama de arquitetura
- Principais funcionalidades

**Responda mentalmente**:
- Por que esse problema? → Comum em fintech, compliance
- Por que blocklist? → Fraude, inadimplência, regulamentações

---

### 3. Arquitetura Backend - Go (5 min)

**O que dizer:**
> "Para o backend, escolhi Go pela performance e simplicidade. Implementei Clean Architecture com 4 camadas bem definidas."

**Mostre código:**

```go
// 1. MODEL (Domain)
type Document struct {
    ID          int
    Number      string
    Blocklisted bool
    CreatedAt   time.Time
}
```

> "Models representam o domínio. Simples e focado."

```go
// 2. REPOSITORY (Data Access)
func (r *DocumentRepository) Create(doc *models.Document) error {
    query := `INSERT INTO documents (number, blocklisted) VALUES ($1, $2)`
    return r.db.Exec(query, doc.Number, doc.Blocklisted)
}
```

> "Repository isola acesso ao banco. Uso SQL puro com prepared statements para segurança."

```go
// 3. SERVICE (Business Logic)
func (s *DocumentService) CreateDocument(req *CreateRequest) error {
    if !validator.IsValidCPF(req.Number) {
        return errors.New("invalid CPF")
    }
    return s.repo.Create(req.Number)
}
```

> "Service contém regras de negócio, como validação de CPF."

```go
// 4. HANDLER (HTTP)
func (h *DocumentHandler) Create(c *gin.Context) {
    var req CreateRequest
    c.BindJSON(&req)

    doc, err := h.service.CreateDocument(&req)
    if err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    c.JSON(201, doc)
}
```

> "Handlers recebem HTTP requests e coordenam."

**Destaque:**
- Separação de responsabilidades
- Testável (cada camada independente)
- Escalável

**Se perguntarem "Por que não ORM?"**
> "SQL puro me deu controle total sobre queries e melhor compreensão do banco. Para um projeto de aprendizado, foi a decisão certa."

---

### 4. Validação de CPF/CNPJ (3 min)

**O que dizer:**
> "Uma parte crítica foi implementar validação correta de CPF e CNPJ. Usei o algoritmo oficial da Receita Federal."

**Mostre código:**

```go
func IsValidCPF(cpf string) bool {
    // Remove formatação
    cpf = onlyDigits(cpf)

    // Verifica tamanho
    if len(cpf) != 11 { return false }

    // Rejeita sequências (111.111.111-11)
    if allDigitsSame(cpf) { return false }

    // Valida dígitos verificadores
    return validateCheckDigits(cpf)
}
```

**Demonstre ao vivo:**
1. Tente CPF inválido: `123.456.789-00` → Erro
2. Tente CPF válido: `123.456.789-09` → Aceita

**Destaque:**
- Validação no backend E frontend
- Feedback imediato ao usuário
- Segurança em camadas

---

### 5. Frontend - Vue 3 Atomic Design (4 min)

**O que dizer:**
> "No frontend, usei Vue 3 com Composition API e TypeScript. Organizei com Atomic Design para escalabilidade."

**Mostre estrutura:**

```
Atoms (básicos)
├── BaseButton
├── BaseInput
└── BaseSelect

Molecules (combinações)
├── FormField = Label + Input + Error
├── Card = Header + Body + Footer
└── TabBar = múltiplos TabButton

Organisms (complexos)
├── DocumentForm = FormFields + Button
├── DocumentTable = Filters + Table + Pagination
└── StatusSection = múltiplos StatusCard
```

**Mostre código de Composable:**

```typescript
// useDocuments.ts - Lógica reutilizável
export function useDocuments() {
  const documents = ref<Document[]>([])
  const loading = ref(false)

  const fetchDocuments = async () => {
    loading.value = true
    const response = await api.list()
    documents.value = response.documents
    loading.value = false
  }

  return { documents, loading, fetchDocuments }
}
```

> "Composables separam lógica de UI. Reutilizável, testável, limpo."

**Destaque:**
- Componentes reutilizáveis
- TypeScript para type safety
- Separação UI/lógica

---

### 6. Demo Ao Vivo (3 min)

**Roteiro da Demo:**

1. **Status** (20s)
   - "Aqui vemos uptime, queries e estatísticas"
   - Destaque contador em tempo real

2. **Adicionar** (30s)
   - Tente CPF inválido: "123"
   - Mostre erro de validação
   - Cadastre CPF válido
   - Mostre redirecionamento automático

3. **Lista** (60s)
   - "Tabela com todos documentos"
   - Busque por número parcial
   - Filtre por "Apenas Bloqueados"
   - Ordene por diferentes campos
   - Teste paginação

4. **Operações** (60s)
   - Bloqueie um documento
   - "Veja que permanecemos na tab"
   - Filtre apenas bloqueados
   - Desbloqueie
   - Delete com modal de confirmação

5. **Swagger** (30s)
   - Abra `/swagger/index.html`
   - "Documentação automática da API"
   - Teste um endpoint ao vivo

**Dicas para Demo:**
- ✅ Tenha dados pré-cadastrados
- ✅ Use tela limpa (sem abas extras)
- ✅ Zoom adequado
- ✅ Narração clara
- ❌ Não improvise muito
- ❌ Não teste features não implementadas

---

### 7. Swagger e Documentação (1 min)

**O que dizer:**
> "Implementei Swagger para documentação automática da API. Isso facilita integração e serve como contrato da API."

**Mostre:**
- Swagger UI
- Schemas de request/response
- Try it out (teste ao vivo)

**Destaque:**
- Gerado automaticamente do código
- Sempre atualizado
- Padrão da indústria

---

### 8. Testes (1 min)

**O que dizer:**
> "Implementei testes unitários, focando em validadores. Usei table-driven tests, padrão em Go."

**Mostre código:**

```go
func TestIsValidCPF(t *testing.T) {
    tests := []struct {
        name     string
        cpf      string
        expected bool
    }{
        {"valid", "12345678909", true},
        {"repeated", "00000000000", false},
        {"short", "123", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := IsValidCPF(tt.cpf)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

**Destaque:**
- ~80% cobertura em validators
- Table-driven tests
- Fácil adicionar casos

---

### 9. Desafios e Aprendizados (2 min)

**O que dizer:**
> "Como primeiro projeto em Go, enfrentei alguns desafios interessantes."

**Conte 2-3 desafios:**

1. **Error Handling Explícito**
   - "Go não tem try/catch, todo erro é tratado explicitamente"
   - "No início parecia verboso, mas torna código previsível"

2. **Validação de CPF/CNPJ**
   - "Algoritmo complexo com múltiplas validações"
   - "Implementei com testes extensivos"

3. **Sincronização Frontend**
   - "Manter estado consistente após operações"
   - "Solução: refresh inteligente sem perder contexto"

**Aprendizados:**
- Go é simples mas poderoso
- Clean Architecture vale a pena
- Testes dão confiança
- UX importa muito

---

### 10. Próximos Passos (1 min)

**O que dizer:**
> "Para produção, implementaria:"

**Liste rapidamente:**
- ✅ Autenticação JWT
- ✅ CI/CD pipeline
- ✅ Deploy em cloud (AWS/GCP)
- ✅ Monitoring (Prometheus/Grafana)
- ✅ Mais testes (integração, E2E)
- ✅ Cache (Redis)
- ✅ Rate limiting

**Dica**: Mostre que pensa em produção, não só POC.

---

### 11. Conclusão (1 min)

**O que dizer:**
> "Construí um sistema fullstack completo, meu primeiro projeto em Go. Apliquei boas práticas de arquitetura, implementei validações complexas, criei interface moderna e documentei tudo. Estou pronto para evoluir este projeto ou aplicar esses conhecimentos em novos desafios."

**Destaque:**
- Fullstack completo
- Clean Architecture
- Atomic Design
- Testes e documentação
- Pronto para produção (com melhorias)

---

## 🎤 Dicas de Apresentação

### Antes da Apresentação

**Preparação Técnica:**
1. ✅ Backend rodando sem erros
2. ✅ Frontend rodando sem erros
3. ✅ Banco com dados de exemplo
4. ✅ Swagger acessível
5. ✅ Todos CPFs de teste válidos
6. ✅ Sem console.logs desnecessários

**Preparação Pessoal:**
1. ✅ Pratique 2-3 vezes antes
2. ✅ Cronometre (15-20min)
3. ✅ Prepare água
4. ✅ Teste microfone/tela
5. ✅ Tenha backup (gravação?)

### Durante a Apresentação

**DO:**
- ✅ Fale com clareza e pausas
- ✅ Mostre entusiasmo
- ✅ Faça contato visual (se presencial)
- ✅ Use gestos naturais
- ✅ Responda honestamente
- ✅ Diga "não sei, mas pesquisaria X"

**DON'T:**
- ❌ Falar muito rápido
- ❌ Ler slides
- ❌ Inventar respostas
- ❌ Criticar tecnologias
- ❌ Demorar em bugs
- ❌ Pedir desculpas demais

### Lidando com Perguntas

**Técnica STAR:**
- **S**ituation: Contexto
- **T**ask: O que precisava fazer
- **A**ction: O que fez
- **R**esult: Resultado

**Exemplo:**
> "Por que Clean Architecture?"
>
> **S**: Projeto precisava ser escalável e testável
>
> **T**: Escolher arquitetura adequada
>
> **A**: Implementei Clean Architecture com camadas bem definidas
>
> **R**: Código organizado, testável, fácil de manter

**Se não souber:**
> "Essa é uma ótima pergunta. Não tenho essa informação agora, mas sei onde pesquisar. [Explicar processo de pesquisa]"

**Se for opinião:**
> "Na minha experiência com este projeto, percebi que X funciona melhor por Y e Z razões."

---

## 📝 Checklist Final

### 1 Dia Antes
- [ ] Rodar projeto do zero
- [ ] Verificar todos endpoints
- [ ] Testar todos fluxos
- [ ] Preparar dados de exemplo
- [ ] Revisar apresentação completa
- [ ] Dormir bem

### 2 Horas Antes
- [ ] Café/refeição leve
- [ ] Banheiro
- [ ] Testar equipamento
- [ ] Abrir aplicações necessárias
- [ ] Fechar abas desnecessárias
- [ ] Modo avião celular

### 30 Minutos Antes
- [ ] Iniciar backend
- [ ] Iniciar frontend
- [ ] Testar Swagger
- [ ] Fazer login em tudo necessário
- [ ] Preparar água
- [ ] Respirar fundo 3x

### Durante
- [ ] Gravar (se possível)
- [ ] Anotar feedback
- [ ] Perguntas interessantes

### Depois
- [ ] Agradecer
- [ ] Pedir feedback
- [ ] Enviar links
- [ ] Follow-up

---

## 🎯 Frases-Chave Preparadas

### Para Impressionar

> "Escolhi Go por sua performance e simplicidade, ideal para APIs de alta escala."

> "Implementei Clean Architecture para garantir testabilidade e manutenibilidade a longo prazo."

> "Validação em múltiplas camadas: frontend para UX, backend para segurança."

> "Atomic Design permite escalar o frontend mantendo consistência."

> "Table-driven tests são o padrão em Go e facilitam adicionar casos de teste."

### Para Desafios

> "Como primeiro projeto em Go, foquei em seguir as convenções da comunidade e boas práticas documentadas."

> "Quando não sabia algo, consultei a documentação oficial e exemplos da comunidade Go."

> "Cada desafio foi uma oportunidade de aprender. Por exemplo, [conte um]."

### Para Futuro

> "Para produção, implementaria autenticação, CI/CD e monitoring completo."

> "Este projeto é uma base sólida para evoluir com features como [X, Y, Z]."

> "Demonstra minha capacidade de aprender novas tecnologias e aplicar design patterns."

---

## 🚨 Possíveis Problemas e Soluções

### Problema: Backend não inicia

**Solução:**
1. Verificar PostgreSQL rodando
2. Verificar variáveis de ambiente
3. Verificar porta 8080 livre

**Backup:** Tenha screenshots/vídeo

### Problema: Erro ao cadastrar

**Solução:**
1. Usar CPF válido conhecido: `123.456.789-09`
2. Verificar conexão com DB
3. Mostrar Swagger como alternativa

### Problema: Pergunta difícil

**Solução:**
> "Excelente pergunta. Não implementei isso ainda, mas minha abordagem seria [X]. Pesquisaria [Y] para validar."

### Problema: Bug ao vivo

**Solução:**
> "Interessante, esse é um edge case que não havia testado. [Anote]. Vou investigar depois. Vamos seguir com [X]."

**Não:**
- Não entre em panic
- Não tente debugar ao vivo
- Não faça suposições

---

## 💪 Motivação Final

**Lembre-se:**
1. Você construiu algo completo e funcional
2. É seu PRIMEIRO projeto em Go
3. Aplicou padrões profissionais
4. Tem documentação e testes
5. Você sabe mais do que imagina

**Você está preparado!**

**Respire, sorria e mostre seu trabalho com orgulho.**

Boa sorte! 🚀
