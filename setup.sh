#!/bin/bash

echo "=========================================="
echo "Neoway - Sistema Completo - Setup"
echo "=========================================="
echo ""

# Verifica se Docker está instalado
if ! command -v docker &> /dev/null; then
    echo "❌ Docker não encontrado. Instale o Docker primeiro."
    echo "https://docs.docker.com/get-docker/"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose não encontrado. Instale o Docker Compose primeiro."
    echo "https://docs.docker.com/compose/install/"
    exit 1
fi

echo "✅ Docker e Docker Compose encontrados"
echo ""

echo "🚀 Iniciando todos os serviços..."
echo "   - PostgreSQL"
echo "   - Backend (API Go)"
echo "   - Frontend (Vue.js)"
echo ""

docker-compose up -d

echo ""
echo "⏳ Aguardando serviços iniciarem..."
sleep 8

echo ""
echo "🌐 Serviços disponíveis:"
echo ""
echo "   Frontend:  http://localhost"
echo "   Backend:   http://localhost:8080/api"
echo "   Status:    http://localhost:8080/api/status"
echo "   Health:    http://localhost:8080/health"
echo ""
echo "🗄️  PostgreSQL:"
echo "   Host: localhost"
echo "   Port: 5432"
echo "   User: postgres"
echo "   Pass: postgres"
echo "   DB:   neoway"
echo ""
echo ""
echo "🧪 Executar testes:"
echo "   docker-compose exec backend go test ./... -v"
echo ""