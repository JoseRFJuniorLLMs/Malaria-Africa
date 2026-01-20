# Angola Malaria Diagnosis System

Sistema híbrido (Edge/Cloud) para diagnóstico automatizado de malária usando microscópios digitais e Inteligência Artificial.

## Estrutura do Projeto

Estilo Monorepo Go Standard Layout:

- **cmd/**: Pontos de entrada (Edge software, Cloud API).
- **internal/**: Lógica de negócio privada (Hardware, AI, Storage).
- **pkg/**: Código compartilhado (Protocolos de comunicação).
- **docs/**: Documentação técnica.

## Pré-requisitos

1.  **Go 1.21+**: [Download](https://go.dev/dl/)
2.  **OpenCV 4.x**: Necessário para o pacote `gocv`.
    -   Windows: Instalar via MinGW e CMake.
    -   Linux: `sudo apt install libopencv-dev`
3.  **Drivers da Câmera**: Drivers proprietários da câmera C-Mount (se USB3 Vision ou GigE).

## Como Rodar

### 1. Edge Device (Laboratório)

```bash
make run-edge
```

Isto iniciará o software que controla a câmera, roda a IA e sincroniza com a nuvem.

### 2. Cloud API (Servidor)

```bash
make cloud
./bin/angola-cloud
```
