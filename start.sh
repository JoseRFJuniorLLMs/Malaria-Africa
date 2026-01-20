#!/bin/bash

echo "🔬 Iniciando Sistema de Detecção de Malária"
echo "=============================================="
echo ""

# Cores para output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Verificar se o modelo existe
if [ ! -f "assets/models/best_yolo.onnx" ]; then
    echo -e "${RED}❌ Modelo não encontrado!${NC}"
    echo ""
    echo "Por favor, execute primeiro:"
    echo "  1. python convert_yolo_to_onnx.py"
    echo "  2. mv best_yolo.onnx assets/models/"
    echo ""
    exit 1
fi

echo -e "${GREEN}✅ Modelo encontrado${NC}"

# Verificar se a pasta static existe
if [ ! -d "static" ]; then
    echo -e "${YELLOW}📁 Criando pasta static...${NC}"
    mkdir -p static
fi

# Copiar index.html se não existir
if [ ! -f "static/index.html" ]; then
    echo -e "${YELLOW}📄 Copiando index.html...${NC}"
    # O arquivo já deve estar na raiz, copie manualmente
    echo "   Por favor, copie index.html para static/"
fi

# Instalar dependências Go
echo -e "${YELLOW}📦 Instalando dependências Go...${NC}"
go mod download

# Compilar
echo -e "${YELLOW}🔨 Compilando servidor...${NC}"
go build -o malaria-server main.go

if [ $? -ne 0 ]; then
    echo -e "${RED}❌ Erro na compilação${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Compilação concluída${NC}"
echo ""

# Executar
echo -e "${GREEN}🚀 Iniciando servidor...${NC}"
echo ""
echo "📹 Acesse: http://localhost:8080"
echo "⌨️  Pressione Ctrl+C para encerrar"
echo ""

./malaria-server