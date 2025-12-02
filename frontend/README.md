# Frontend - Neoway

Interface web SPA em Vue.js 3 para gerenciamento de CPF/CNPJ com CRUD completo, filtros e ordenação.

## 🚀 Tecnologias

- **Vue.js 3.4** - Framework JavaScript progressivo
- **TypeScript 5.3** - Superset tipado do JavaScript
- **Vite 5.0** - Build tool e dev server
- **Axios 1.6** - Cliente HTTP
- **Nginx** - Web server (produção)

## 📋 Funcionalidades

- ✅ Dashboard com status do servidor
- ✅ Formulário para adicionar CPF/CNPJ
- ✅ Listagem paginada de documentos
- ✅ Filtros em tempo real (busca e blocklist)
- ✅ Ordenação por múltiplos campos
- ✅ Ações de bloquear/desbloquear
- ✅ Modal de confirmação para exclusão
- ✅ Feedback visual (sucesso/erro)
- ✅ Interface responsiva (mobile-first)
- ✅ Debounce na busca (500ms)

## 🏗️ Estrutura

```
frontend/
├── src/
│   ├── App.vue          # Componente principal
│   ├── api.ts           # Cliente HTTP (Axios)
│   ├── types.ts         # Tipos TypeScript
│   ├── main.ts          # Ponto de entrada
│   └── style.css        # Estilos globais
├── public/
├── index.html
├── vite.config.ts
├── tsconfig.json
├── package.json
├── Dockerfile
├── nginx.conf
└── .env.example
```

## 🔧 Pré-requisitos

### Com Docker
- Docker >= 20.10

### Sem Docker
- Node.js >= 20.x
- npm >= 10.x

## 🚀 Instalação e Execução

### Opção 1: Script de Setup (+ Fácil)

```bash
# Execute o script de setup automático
./setup.sh
```

O script irá:
- Verificar dependências (Docker, Docker Compose)
- Criar arquivo `.env` se não existir
- Iniciar frontend
- Mostrar informações de acesso

**Acesse:** http://localhost:5173

**⚠️ Importante:** O frontend precisa do backend rodando. Use o docker-compose da raiz para rodar tudo junto.

### Opção 2: Docker Compose Manual

```bash
# Inicia frontend
docker-compose up -d

# Ver logs
docker-compose logs -f

# Parar
docker-compose down
```

### Opção 3: Desenvolvimento Local

1. **Instale as dependências:**
```bash
npm install
```

2. **Configure as variáveis de ambiente (opcional):**
```bash
cp .env.example .env
# Edite .env se necessário
```

Exemplo de `.env`:
```env
VITE_API_URL=http://localhost:8080/api
```

3. **Inicie o servidor de desenvolvimento:**
```bash
npm run dev
```

4. **Acesse:** http://localhost:5173

### Build para Produção

```bash
npm run build
```

Os arquivos otimizados serão gerados em `dist/`.

### Preview do Build

```bash
npm run preview
```

## 🎨 Interface

### Gerenciamento de Documentos

**Adicionar:**
- Input para CPF/CNPJ
- Validação em tempo real
- Feedback de sucesso/erro

**Listar:**
- Tabela responsiva
- Paginação
- Ordenação por colunas
- Badges de status

**Filtros:**
- Busca por número (com debounce)
- Filtro por blocklist
- Ordenação customizável

**Ações:**
- Bloquear/Desbloquear
- Excluir com confirmação
- Feedback visual imediato

## TypeScript (tsconfig.json)

- Strict mode habilitado
- ES2020 target
- Module: ESNext
- Tipos para Vue, Vite

## 📦 Scripts

```json
{
  "dev": "vite",                    // Dev server
  "build": "vite build",            // Build produção
  "preview": "vite preview",        // Preview build
  "type-check": "vue-tsc --noEmit"  // Verificar tipos
}
```

---
**Desenvolvido com Vue 3, TypeScript e Vite**