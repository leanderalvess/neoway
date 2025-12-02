#!/bin/bash

echo "=========================================="
echo "Neoway Backend - Setup"
echo "=========================================="
echo ""

# Verifica se Docker está instalado
if ! command -v docker &> /dev/null; then
    echo "❌ Docker não encontrado. Instale o Docker primeiro."
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose não encontrado. Instale o Docker Compose primeiro."
    exit 1
fi

echo "✅ Docker e Docker Compose encontrados"
echo ""

# Cria arquivo .env se não existir
if [ ! -f ".env" ]; then
    echo "📝 Criando arquivo .env..."
    cp .env.example .env
    echo "✅ Arquivo .env criado"
else
    echo "ℹ️  Arquivo .env já existe"
fi

echo ""
echo "🚀 Iniciando containers (Backend + PostgreSQL)..."
echo ""

docker-compose up -d

echo ""
echo "⏳ Aguardando serviços iniciarem..."
sleep 5

echo ""
echo "=========================================="
echo "✅ Setup concluído!"
echo "=========================================="
echo ""
echo "🌐 Backend disponível em:"
echo "   API:    http://localhost:8080/api"
echo "   Status: http://localhost:8080/api/status"
echo "   Health: http://localhost:8080/health"
echo ""
echo "🗄️  PostgreSQL:"
echo "   Host: localhost"
echo "   Port: 5432"
echo "   User: postgres"
echo "   Pass: postgres"
echo "   DB:   neoway"
echo ""
echo "📊 Para ver os logs:"
echo "   docker-compose logs -f"
echo ""
echo "🛑 Para parar:"
echo "   docker-compose down"
echo ""
