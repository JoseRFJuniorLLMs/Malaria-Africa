package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"gocv.io/x/gocv"
)

// Configurações do modelo
const (
	ModelInputWidth  = 640
	ModelInputHeight = 640
	ConfThreshold    = 0.25
	IOUThreshold     = 0.45
	ClassInfected    = 0
	ClassUninfected  = 1
)

// Detection representa uma detecção
type Detection struct {
	Box        image.Rectangle `json:"box"`
	Confidence float32         `json:"confidence"`
	ClassID    int             `json:"classId"`
	ClassName  string          `json:"className"`
}

// StreamFrame representa um frame processado
type StreamFrame struct {
	Image          string      `json:"image"`
	Detections     []Detection `json:"detections"`
	InfectedCount  int         `json:"infectedCount"`
	TotalCount     int         `json:"totalCount"`
	ProcessingTime float64     `json:"processingTime"`
	FPS            float64     `json:"fps"`
	Timestamp      int64       `json:"timestamp"`
}

// MalariaDetector encapsula o modelo
type MalariaDetector struct {
	net        *gocv.Net
	classNames []string
	mu         sync.Mutex
}

// Stats mantém estatísticas
type Stats struct {
	TotalFrames     int64
	TotalDetections int64
	TotalInfected   int64
	AvgFPS          float64
	mu              sync.Mutex
}

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Permitir todas as origens (ajuste em produção)
		},
	}
	detector *MalariaDetector
	stats    Stats
)

func NewMalariaDetector(modelPath string) (*MalariaDetector, error) {
	net := gocv.ReadNet(modelPath, "")
	if net.Empty() {
		return nil, fmt.Errorf("falha ao carregar modelo: %s", modelPath)
	}

	net.SetPreferableBackend(gocv.NetBackendDefault)
	net.SetPreferableTarget(gocv.NetTargetCPU)

	return &MalariaDetector{
		net:        &net,
		classNames: []string{"infected", "uninfected"},
	}, nil
}

func (md *MalariaDetector) Close() {
	if md.net != nil {
		md.net.Close()
	}
}

func (md *MalariaDetector) Preprocess(img gocv.Mat) gocv.Mat {
	blob := gocv.BlobFromImage(
		img,
		1.0/255.0,
		image.Pt(ModelInputWidth, ModelInputHeight),
		gocv.NewScalar(0, 0, 0, 0),
		true,
		false,
	)
	return blob
}

func (md *MalariaDetector) Detect(img gocv.Mat) ([]Detection, error) {
	md.mu.Lock()
	defer md.mu.Unlock()

	blob := md.Preprocess(img)
	defer blob.Close()

	md.net.SetInput(blob, "")
	output := md.net.Forward("")
	defer output.Close()

	detections := md.Postprocess(output, img.Cols(), img.Rows())
	return detections, nil
}

func (md *MalariaDetector) Postprocess(output gocv.Mat, imgWidth, imgHeight int) []Detection {
	var detections []Detection

	data := output.Reshape(1, 0)
	scaleX := float32(imgWidth) / float32(ModelInputWidth)
	scaleY := float32(imgHeight) / float32(ModelInputHeight)

	cols := data.Cols()

	for i := 0; i < cols; i++ {
		xCenter := data.GetFloatAt(0, i)
		yCenter := data.GetFloatAt(1, i)
		width := data.GetFloatAt(2, i)
		height := data.GetFloatAt(3, i)

		var maxConf float32
		var classID int

		for c := 0; c < len(md.classNames); c++ {
			conf := data.GetFloatAt(4+c, i)
			if conf > maxConf {
				maxConf = conf
				classID = c
			}
		}

		if maxConf < ConfThreshold {
			continue
		}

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

	return md.ApplyNMS(detections)
}

func (md *MalariaDetector) ApplyNMS(detections []Detection) []Detection {
	if len(detections) == 0 {
		return detections
	}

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

		for j := i + 1; j < len(detections); j++ {
			if suppressed[j] {
				continue
			}
			iou := calculateIOU(detections[i].Box, detections[j].Box)
			if iou > IOUThreshold {
				suppressed[j] = true
			}
		}
	}

	return result
}

func calculateIOU(box1, box2 image.Rectangle) float32 {
	x1 := math.Max(float64(box1.Min.X), float64(box2.Min.X))
	y1 := math.Max(float64(box1.Min.Y), float64(box2.Min.Y))
	x2 := math.Min(float64(box1.Max.X), float64(box2.Max.X))
	y2 := math.Min(float64(box1.Max.Y), float64(box2.Max.Y))

	intersection := math.Max(0, x2-x1) * math.Max(0, y2-y1)
	area1 := float64(box1.Dx() * box1.Dy())
	area2 := float64(box2.Dx() * box2.Dy())
	union := area1 + area2 - intersection

	if union == 0 {
		return 0
	}
	return float32(intersection / union)
}

func drawDetections(img *gocv.Mat, detections []Detection) int {
	infectedCount := 0

	for _, det := range detections {
		var boxColor color.RGBA
		if det.ClassID == ClassInfected {
			boxColor = color.RGBA{255, 0, 0, 0}
			infectedCount++
		} else {
			boxColor = color.RGBA{0, 255, 0, 0}
		}

		gocv.Rectangle(img, det.Box, boxColor, 3)

		label := fmt.Sprintf("%s: %.0f%%", det.ClassName, det.Confidence*100)
		textSize := gocv.GetTextSize(label, gocv.FontHersheySimplex, 0.6, 2)

		textBox := image.Rect(
			det.Box.Min.X,
			det.Box.Min.Y-textSize.Y-10,
			det.Box.Min.X+textSize.X+10,
			det.Box.Min.Y,
		)
		gocv.Rectangle(img, textBox, boxColor, -1)

		gocv.PutText(
			img,
			label,
			image.Pt(det.Box.Min.X+5, det.Box.Min.Y-5),
			gocv.FontHersheySimplex,
			0.6,
			color.RGBA{255, 255, 255, 0},
			2,
		)
	}

	return infectedCount
}

func matToBase64(img gocv.Mat) string {
	buf, _ := gocv.IMEncode(".jpg", img)
	defer buf.Close()
	return base64.StdEncoding.EncodeToString(buf.GetBytes())
}

// Handler WebSocket para streaming
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Erro no upgrade WebSocket: %v", err)
		return
	}
	defer conn.Close()

	log.Println("Cliente conectado")

	// Abrir câmera (0 = câmera padrão, ou use URL RTSP para microscópio)
	webcam, err := gocv.OpenVideoCapture(0)
	if err != nil {
		log.Printf("Erro ao abrir câmera: %v", err)
		conn.WriteJSON(map[string]string{"error": "Falha ao abrir câmera"})
		return
	}
	defer webcam.Close()

	img := gocv.NewMat()
	defer img.Close()

	fpsCounter := 0
	fpsStart := time.Now()
	currentFPS := 0.0

	log.Println("Iniciando streaming...")

	for {
		// Ler frame da câmera
		if ok := webcam.Read(&img); !ok || img.Empty() {
			log.Println("Frame vazio, encerrando")
			break
		}

		startTime := time.Now()

		// Executar detecção
		detections, err := detector.Detect(img)
		if err != nil {
			log.Printf("Erro na detecção: %v", err)
			continue
		}

		// Desenhar detecções
		infectedCount := drawDetections(&img, detections)

		// Adicionar informações no frame
		info := fmt.Sprintf("FPS: %.1f | Detectados: %d | Infectados: %d",
			currentFPS, len(detections), infectedCount)
		gocv.PutText(
			&img,
			info,
			image.Pt(10, 30),
			gocv.FontHersheySimplex,
			0.7,
			color.RGBA{0, 255, 255, 0},
			2,
		)

		processingTime := time.Since(startTime).Seconds() * 1000

		// Calcular FPS
		fpsCounter++
		if time.Since(fpsStart).Seconds() >= 1.0 {
			currentFPS = float64(fpsCounter) / time.Since(fpsStart).Seconds()
			fpsCounter = 0
			fpsStart = time.Now()
		}

		// Atualizar estatísticas
		stats.mu.Lock()
		stats.TotalFrames++
		stats.TotalDetections += int64(len(detections))
		stats.TotalInfected += int64(infectedCount)
		stats.AvgFPS = currentFPS
		stats.mu.Unlock()

		// Preparar frame para envio
		frame := StreamFrame{
			Image:          "data:image/jpeg;base64," + matToBase64(img),
			Detections:     detections,
			InfectedCount:  infectedCount,
			TotalCount:     len(detections),
			ProcessingTime: processingTime,
			FPS:            currentFPS,
			Timestamp:      time.Now().UnixMilli(),
		}

		// Enviar via WebSocket
		if err := conn.WriteJSON(frame); err != nil {
			log.Printf("Erro ao enviar frame: %v", err)
			break
		}

		// Pequeno delay para não sobrecarregar
		time.Sleep(33 * time.Millisecond) // ~30 FPS
	}

	log.Println("Cliente desconectado")
}

// Handler para estatísticas
func handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	stats.mu.Lock()
	json.NewEncoder(w).Encode(stats)
	stats.mu.Unlock()
}

// Servir arquivos estáticos
func handleStatic(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/"+r.URL.Path[1:])
}

func main() {
	fmt.Println("🔬 Servidor de Detecção de Malária")
	fmt.Println("=" + string(make([]byte, 50)))

	// Carregar modelo
	var err error
	detector, err = NewMalariaDetector("assets/models/best_yolo.onnx")
	if err != nil {
		log.Fatalf("❌ Erro ao carregar modelo: %v", err)
	}
	defer detector.Close()

	fmt.Println("✅ Modelo carregado com sucesso!")

	// Configurar rotas
	http.HandleFunc("/ws", handleWebSocket)
	http.HandleFunc("/api/stats", handleStats)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})

	// Servir arquivos estáticos
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	port := ":8080"
	fmt.Printf("\n🚀 Servidor rodando em http://localhost%s\n", port)
	fmt.Println("📹 Acesse o navegador para ver o stream da câmera")
	fmt.Println("\nPressione Ctrl+C para encerrar\n")

	log.Fatal(http.ListenAndServe(port, nil))
}
