"""
Script para converter o modelo YOLOv8 de PyTorch (.pt) para ONNX
Baseado no config.json do modelo fbononibelloepoch/malaria-detection
"""

from ultralytics import YOLO
import os

def convert_model():
    print("🔄 Iniciando conversão do modelo...")
    
    # Caminho do modelo baixado
    model_path = "best_yolo.pt"
    
    # Verificar se o arquivo existe
    if not os.path.exists(model_path):
        print(f"❌ Erro: Arquivo {model_path} não encontrado!")
        print("\nPara baixar o modelo:")
        print("1. Acesse: https://huggingface.co/fbononibelloepoch/malaria-detection")
        print("2. Baixe o arquivo 'best_yolo.pt' (~19MB)")
        print("3. Coloque-o na mesma pasta deste script")
        return False
    
    try:
        # Carregar o modelo
        print(f"📦 Carregando modelo: {model_path}")
        model = YOLO(model_path)
        
        # Exportar para ONNX com as configurações corretas
        # imgsz=640 conforme especificado no config.json
        print("🔧 Exportando para ONNX (640x640)...")
        model.export(
            format='onnx',
            imgsz=640,           # Tamanho de entrada do config.json
            simplify=True,       # Simplifica o grafo ONNX
            opset=12,            # Versão do ONNX (compatibilidade)
            dynamic=False        # Tamanho fixo para melhor performance
        )
        
        # O arquivo será salvo como best_yolo.onnx
        output_path = model_path.replace('.pt', '.onnx')
        
        if os.path.exists(output_path):
            file_size = os.path.getsize(output_path) / (1024 * 1024)
            print(f"✅ Conversão concluída com sucesso!")
            print(f"📄 Arquivo ONNX: {output_path}")
            print(f"📊 Tamanho: {file_size:.2f} MB")
            print(f"\n📋 Próximos passos:")
            print(f"1. Mova '{output_path}' para 'assets/models/' no seu projeto Go")
            print(f"2. Execute o código Go para testar a inferência")
            return True
        else:
            print("❌ Erro: Arquivo ONNX não foi criado")
            return False
            
    except Exception as e:
        print(f"❌ Erro durante a conversão: {e}")
        return False

if __name__ == "__main__":
    print("=" * 60)
    print("Conversor YOLOv8 (PyTorch → ONNX)")
    print("Modelo: fbononibelloepoch/malaria-detection")
    print("=" * 60)
    print()
    
    success = convert_model()
    
    if success:
        print("\n🎉 Tudo pronto para usar no Go!")
    else:
        print("\n⚠️  A conversão falhou. Verifique os erros acima.")