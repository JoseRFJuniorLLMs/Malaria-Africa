package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"gocv.io/x/gocv"
)

// Configurações extraídas do config.json
const (
	ModelInputWidth  = 640
	ModelInputHeight = 640
	ConfThreshold    = 0.25 // Confiança mínima para detecção
	IOUThreshold     = 0.45 // Threshold para Non-Maximum Suppression
	ClassInfected    = 0    // ID da classe "infected"
	ClassUninfected  = 1    // ID da classe "uninfected"
)

// Detection representa uma detecção do modelo
type Detection struct {
	Box        image.Rectangle
	Confidence float32
	ClassID    int
	ClassName  string
}

// MalariaDetector encapsula o modelo e suas operações
type MalariaDetector struct {
	net        *gocv.Net
	classNames []string
}

// NewMalariaDetector cria um novo detector
func NewMalariaDetector(modelPath string) (*MalariaDetector, error) {
	// Carregar o modelo ONNX
	net := gocv.ReadNet(modelPath, "")
	if net.Empty() {
		return nil, fmt.Errorf("falha ao carregar modelo: %s", modelPath)
	}

	// Configurar backend e target
	net.SetPreferableBackend(gocv.NetBackendDefault)
	net.SetPreferableTarget(gocv.NetTargetCPU)

	detector := &MalariaDetector{
		net:        &net,
		classNames: []string{"infected", "uninfected"},
	}

	fmt.Println("✅ Modelo carregado com sucesso!")
	return detector, nil
}

// Close libera os recursos
func (md *MalariaDetector) Close() {
	if md.net != nil {
		md.net.Close()
	}
}

// Preprocess prepara a imagem para inferência
func (md *MalariaDetector) Preprocess(img gocv.Mat) gocv.Mat {
	// Criar blob conforme preprocessor_config.json
	// do_resize: true, do_normalize: true
	// size: 640x640
	// Normalização: (pixel/255.0 - mean) / std
	// Para simplificar, usamos normalização padrão do YOLO (pixel/255.0)

	blob := gocv.BlobFromImage(
		img,
		1.0/255.0, // Scale factor (normalização)
		image.Pt(ModelInputWidth, ModelInputHeight), // Resize para 640x640
		gocv.NewScalar(0, 0, 0, 0),                  // Mean subtraction (0 para YOLO)
		true,                                        // SwapRB (BGR -> RGB)
		false,                                       // Crop
	)

	return blob
}

// Detect executa a detecção na imagem
func (md *MalariaDetector) Detect(img gocv.Mat) ([]Detection, error) {
	// 1. Pré-processamento
	blob := md.Preprocess(img)
	defer blob.Close()

	// 2. Inferência
	md.net.SetInput(blob, "")
	output := md.net.Forward("")
	defer output.Close()

	// 3. Pós-processamento
	detections := md.Postprocess(output, img.Cols(), img.Rows())

	return detections, nil
}

// Postprocess processa a saída do modelo YOLOv8
func (md *MalariaDetector) Postprocess(output gocv.Mat, imgWidth, imgHeight int) []Detection {
	var detections []Detection

	// YOLOv8 output shape: [1, 84, 8400] ou similar
	// Onde: 84 = 4 (bbox) + 80 (classes), mas nosso modelo tem 2 classes
	// Então: 84 = 4 (bbox) + 2 (classes)

	// Reshape para processar
	data := output.Reshape(1, 0)

	// Calcular fatores de escala
	scaleX := float32(imgWidth) / float32(ModelInputWidth)
	scaleY := float32(imgHeight) / float32(ModelInputHeight)

	// Para cada detecção
	rows := data.Rows()
	cols := data.Cols()

	for i := 0; i < cols; i++ {
		// YOLOv8 formato: [x_center, y_center, width, height, conf_class0, conf_class1, ...]

		// Extrair coordenadas
		xCenter := data.GetFloatAt(0, i)
		yCenter := data.GetFloatAt(1, i)
		width := data.GetFloatAt(2, i)
		height := data.GetFloatAt(3, i)

		// Extrair confidências das classes
		var maxConf float32
		var classID int

		for c := 0; c < len(md.classNames); c++ {
			conf := data.GetFloatAt(4+c, i)
			if conf > maxConf {
				maxConf = conf
				classID = c
			}
		}

		// Filtrar por threshold de confiança
		if maxConf < ConfThreshold {
			continue
		}

		// Converter de centro para canto superior esquerdo
		x1 := (xCenter - width/2) * scaleX
		y1 := (yCenter - height/2) * scaleY
		x2 := (xCenter + width/2) * scaleX
		y2 := (yCenter + height/2) * scaleY

		detection := Detection{
			Box: image.Rect(
				int(x1), int(y1),
				int(x2), int(y2),
			),
			Confidence: maxConf,
			ClassID:    classID,
			ClassName:  md.classNames[classID],
		}

		detections = append(detections, detection)
	}

	// Aplicar Non-Maximum Suppression
	detections = md.ApplyNMS(detections)

	return detections
}

// ApplyNMS aplica Non-Maximum Suppression para remover duplicatas
func (md *MalariaDetector) ApplyNMS(detections []Detection) []Detection {
	if len(detections) == 0 {
		return detections
	}

	// Ordenar por confiança (maior primeiro)
	sort.Slice(detections, func(i, j int) bool {
		return detections[i].Confidence > detections[j].Confidence
	})

	var result []Detection
	suppressed := make([]bool, len(detections))

	for i := 0; i < len(detections); i++ {
		if suppressed[i] {
			continue
		}

		result = append(result, detections[i])

		// Suprimir detecções sobrepostas
		for j := i + 1; j < len(detections); j++ {
			if suppressed[j] {
				continue
			}

			// Calcular IoU
			iou := calculateIOU(detections[i].Box, detections[j].Box)
			if iou > IOUThreshold {
				suppressed[j] = true
			}
		}
	}

	return result
}

// calculateIOU calcula Intersection over Union entre duas caixas
func calculateIOU(box1, box2 image.Rectangle) float32 {
	// Interseção
	x1 := math.Max(float64(box1.Min.X), float64(box2.Min.X))
	y1 := math.Max(float64(box1.Min.Y), float64(box2.Min.Y))
	x2 := math.Min(float64(box1.Max.X), float64(box2.Max.X))
	y2 := math.Min(float64(box1.Max.Y), float64(box2.Max.Y))

	intersection := math.Max(0, x2-x1) * math.Max(0, y2-y1)

	// Áreas
	area1 := float64(box1.Dx() * box1.Dy())
	area2 := float64(box2.Dx() * box2.Dy())

	// União
	union := area1 + area2 - intersection

	if union == 0 {
		return 0
	}

	return float32(intersection / union)
}

// DrawDetections desenha as detecções na imagem
func DrawDetections(img *gocv.Mat, detections []Detection) int {
	infectedCount := 0

	for _, det := range detections {
		// Escolher cor baseado na classe
		var boxColor color.RGBA
		if det.ClassID == ClassInfected {
			boxColor = color.RGBA{255, 0, 0, 0} // Vermelho para infectado
			infectedCount++
		} else {
			boxColor = color.RGBA{0, 255, 0, 0} // Verde para não infectado
		}

		// Desenhar retângulo
		gocv.Rectangle(img, det.Box, boxColor, 2)

		// Preparar texto
		label := fmt.Sprintf("%s: %.2f", det.ClassName, det.Confidence)

		// Desenhar fundo do texto
		textSize := gocv.GetTextSize(label, gocv.FontHersheySimplex, 0.5, 1)
		textBox := image.Rect(
			det.Box.Min.X,
			det.Box.Min.Y-textSize.Y-10,
			det.Box.Min.X+textSize.X+10,
			det.Box.Min.Y,
		)
		gocv.Rectangle(img, textBox, boxColor, -1)

		// Desenhar texto
		gocv.PutText(
			img,
			label,
			image.Pt(det.Box.Min.X+5, det.Box.Min.Y-5),
			gocv.FontHersheySimplex,
			0.5,
			color.RGBA{255, 255, 255, 0},
			1,
		)
	}

	return infectedCount
}

func main() {
	fmt.Println("🔬 Sistema de Detecção de Malária - YOLOv8")
	fmt.Println("=" + string(make([]byte, 50)))

	// Carregar modelo
	detector, err := NewMalariaDetector("assets/models/best_yolo.onnx")
	if err != nil {
		fmt.Printf("❌ Erro ao carregar modelo: %v\n", err)
		return
	}
	defer detector.Close()

	// Carregar imagem de teste
	imgPath := "laminas/exemplo_microscopio.jpg"
	img := gocv.IMRead(imgPath, gocv.IMReadColor)
	if img.Empty() {
		fmt.Printf("❌ Erro ao carregar imagem: %s\n", imgPath)
		return
	}
	defer img.Close()

	fmt.Printf("📸 Imagem carregada: %dx%d\n", img.Cols(), img.Rows())

	// Executar detecção
	fmt.Println("🔍 Executando detecção...")
	detections, err := detector.Detect(img)
	if err != nil {
		fmt.Printf("❌ Erro durante detecção: %v\n", err)
		return
	}

	// Desenhar resultados
	infectedCount := DrawDetections(&img, detections)

	// Mostrar estatísticas
	fmt.Println("\n📊 Resultados:")
	fmt.Printf("   Total de detecções: %d\n", len(detections))
	fmt.Printf("   Células infectadas: %d\n", infectedCount)
	fmt.Printf("   Células saudáveis: %d\n", len(detections)-infectedCount)

	// Exibir detecções individuais
	if len(detections) > 0 {
		fmt.Println("\n🎯 Detecções:")
		for i, det := range detections {
			fmt.Printf("   %d. %s (%.1f%%) em [%d,%d,%d,%d]\n",
				i+1, det.ClassName, det.Confidence*100,
				det.Box.Min.X, det.Box.Min.Y,
				det.Box.Max.X, det.Box.Max.Y)
		}
	}

	// Salvar resultado
	outputPath := "resultado_deteccao.jpg"
	if gocv.IMWrite(outputPath, img) {
		fmt.Printf("\n✅ Resultado salvo em: %s\n", outputPath)
	}

	// Mostrar na janela (opcional)
	window := gocv.NewWindow("Detecção de Malária")
	defer window.Close()

	window.IMShow(img)
	fmt.Println("\n⌨️  Pressione qualquer tecla na janela para sair...")
	window.WaitKey(0)
}
