"""
Script para testar o modelo de detecção de malária
Útil para validar o modelo antes de usar no Go
"""

from ultralytics import YOLO
import cv2
import os

def test_model(model_path, image_path):
    """
    Testa o modelo com uma imagem
    """
    print("🔬 Testando Modelo de Detecção de Malária")
    print("=" * 60)
    
    # Verificar se os arquivos existem
    if not os.path.exists(model_path):
        print(f"❌ Modelo não encontrado: {model_path}")
        return
    
    if not os.path.exists(image_path):
        print(f"❌ Imagem não encontrada: {image_path}")
        return
    
    try:
        # Carregar modelo
        print(f"📦 Carregando modelo: {model_path}")
        model = YOLO(model_path)
        
        # Carregar imagem
        print(f"📸 Carregando imagem: {image_path}")
        img = cv2.imread(image_path)
        if img is None:
            print("❌ Falha ao carregar imagem")
            return
        
        print(f"   Dimensões: {img.shape[1]}x{img.shape[0]}")
        
        # Executar inferência
        print("\n🔍 Executando detecção...")
        results = model(
            image_path,
            conf=0.25,      # Confiança mínima (do config.json)
            iou=0.45,       # IoU threshold (do config.json)
            imgsz=640,      # Tamanho de entrada (do config.json)
            verbose=False
        )
        
        # Processar resultados
        result = results[0]
        boxes = result.boxes
        
        print("\n📊 Resultados:")
        print(f"   Total de detecções: {len(boxes)}")
        
        # Contar por classe
        infected_count = 0
        uninfected_count = 0
        
        if len(boxes) > 0:
            print("\n🎯 Detecções individuais:")
            for i, box in enumerate(boxes):
                cls_id = int(box.cls[0])
                conf = float(box.conf[0])
                xyxy = box.xyxy[0].tolist()
                
                class_names = ["infected", "uninfected"]
                class_name = class_names[cls_id]
                
                if cls_id == 0:
                    infected_count += 1
                    emoji = "🦠"
                else:
                    uninfected_count += 1
                    emoji = "✅"
                
                print(f"   {i+1}. {emoji} {class_name.upper()}: {conf*100:.1f}%")
                print(f"      Posição: [{int(xyxy[0])}, {int(xyxy[1])}, {int(xyxy[2])}, {int(xyxy[3])}]")
        
        print(f"\n📈 Resumo:")
        print(f"   🦠 Células infectadas: {infected_count}")
        print(f"   ✅ Células saudáveis: {uninfected_count}")
        
        # Salvar resultado com anotações
        output_path = "resultado_python.jpg"
        annotated = result.plot()
        cv2.imwrite(output_path, annotated)
        print(f"\n💾 Resultado salvo em: {output_path}")
        
        # Exibir informações técnicas
        print("\n🔧 Informações Técnicas:")
        print(f"   Modelo: {model.model_name if hasattr(model, 'model_name') else 'YOLOv8'}")
        print(f"   Classes: {model.names}")
        print(f"   Input size: 640x640")
        print(f"   Confidence threshold: 0.25")
        print(f"   IoU threshold: 0.45")
        
    except Exception as e:
        print(f"\n❌ Erro durante o teste: {e}")
        import traceback
        traceback.print_exc()

def download_test_image():
    """
    Baixa uma imagem de teste se não existir
    """
    test_image = "test_malaria.jpg"
    
    if os.path.exists(test_image):
        return test_image
    
    print("📥 Baixando imagem de teste...")
    
    # Você pode adicionar código para baixar uma imagem de teste
    # Por exemplo, de um dataset público
    
    print("⚠️  Coloque manualmente uma imagem em 'test_malaria.jpg'")
    return None

if __name__ == "__main__":
    # Configurações
    MODEL_PATH = "best_yolo.pt"  # Ou "best_yolo.onnx" se já converteu
    IMAGE_PATH = "test_malaria.jpg"  # Sua imagem de teste
    
    # Verificar se precisa de imagem de teste
    if not os.path.exists(IMAGE_PATH):
        print(f"⚠️  Imagem de teste não encontrada: {IMAGE_PATH}")
        print("Por favor, forneça uma imagem de lâmina de microscópio")
        print("Você pode:")
        print("1. Colocar uma imagem em 'test_malaria.jpg'")
        print("2. Modificar IMAGE_PATH no script")
    else:
        test_model(MODEL_PATH, IMAGE_PATH)