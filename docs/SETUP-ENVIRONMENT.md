# Configuração do Ambiente

Este projeto utiliza **GoCV** (bindings para OpenCV) e **ONNX Runtime**. A configuração correta do ambiente é crítica.

## 1. Instalando OpenCV (GoCV)

### Linux (Ubuntu/Debian)
```bash
sudo apt-get update
sudo apt-get install -y libopencv-dev
```

### Windows
Recomendamos usar o script `win_build_opencv.cmd` fornecido pelo repositório do GoCV ou instalar via Chocolatey se disponível, mas a compilação manual com MinGW é a mais estável.

## 2. Modelo de IA
O arquivo `.onnx` não é versionado no Git por ser grande.
1.  Baixe o modelo v1.0 do Google Drive (Link Pendente).
2.  Coloque em `assets/models/yolov8.onnx`.

## 3. Variáveis de Ambiente (.env)
Crie um arquivo `.env` na raiz para o Backend (Cloud):

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=password
S3_BUCKET=laminas-malaria
AI_CONFIDENCE_THRESHOLD=0.75
```
