#!/bin/bash

echo "=========================================="
echo "Neoway Frontend - Setup"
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
echo "🚀 Iniciando container (Frontend)..."
echo ""

docker-compose up -d

echo ""
echo "⏳ Aguardando serviço iniciar..."
sleep 3

echo ""
echo "=========================================="
echo "✅ Setup concluído!"
echo "=========================================="
echo ""
echo "🌐 Frontend disponível em:"
echo "   http://localhost"
echo ""
echo "⚠️  IMPORTANTE:"
echo "   O frontend precisa do backend rodando!"
echo "   Execute o setup do backend ou use o docker-compose da raiz."
echo ""
echo "📊 Para ver os logs:"
echo "   docker-compose logs -f"
echo ""
echo "🛑 Para parar:"
echo "   docker-compose down"
echo ""
