# Manual de Hardware (BDS400 & Câmera)

## 1. Acoplamento da Câmera
1.  Remova a tampa de proteção do tubo trinocular do microscópio BDS400.
2.  Rosqueie o adaptador C-Mount (0.5x recomendado) na câmera industrial.
3.  Insira o conjunto no tubo trinocular.
4.  Conecte o cabo USB3.0 na porta azul do PC (Edge Device).

## 2. Calibração Inicial
Antes de iniciar o software `make run-edge`:
1.  Coloque uma lâmina de calibração ou amostra conhecida.
2.  Foque usando as oculares (olhos).
3.  Abra o software de visualização crua da câmera (ex: `guvcview` no Linux) se necessário.
4.  Ajuste o foco fino do C-Mount até que a imagem na tela esteja nítida, coincidindo com o foco das oculares.

## 3. Requisitos de Iluminação
- Ajuste o condensador Abbe para o campo claro.
- Mantenha o LED em intensidade média (evite saturação da imagem digital).
