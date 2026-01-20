package ai

import (
	"fmt"
)

type InferenceEngine struct {
	modelPath string
	threshold float32
}

func NewInferenceEngine(modelPath string, threshold float32) *InferenceEngine {
	fmt.Printf("🧠 Carregando Modelo ONNX: %s\n", modelPath)
	// Here we would load:
	// model, err := onnxruntime.NewSession(modelPath)

	return &InferenceEngine{
		modelPath: modelPath,
		threshold: threshold,
	}
}

func (e *InferenceEngine) Predit(image []byte) (string, error) {
	fmt.Println("🧠 Analisando imagem...")
	// Run inference
	return "Negative", nil
}
