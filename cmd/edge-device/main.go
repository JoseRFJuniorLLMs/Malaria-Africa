package main

import (
	"fmt"
	"log"
	"time"

	"github.com/web2ajax/angola-malaria-system/internal/hardware"
)

func main() {
	fmt.Println("🔬 Iniciando ANGOLA Edge Device (Laboratory Software)...")

	// 1. Load Config (Simulated)
	fmt.Println("📄 Carregando configurações...")

	// 2. Initialize Camera
	fmt.Println("📷 Inicializando Câmera do Microscópio...")
	cam, err := hardware.NewCamera(0)
	if err != nil {
		log.Fatalf("❌ Erro ao abrir câmera: %v", err)
	}
	defer cam.Close()

	fmt.Printf("✅ Câmera iniciada! Resolução: %dx%d\n", cam.Width(), cam.Height())

	// 3. Main Loop
	fmt.Println("🚀 Sistema pronto. Aguardando lâminas...")
	for {
		// Simulation of main loop
		time.Sleep(5 * time.Second)
		fmt.Println("... Monitorando ...")
	}
}
