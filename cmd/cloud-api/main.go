package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("☁️  Iniciando ANGOLA Cloud API...")

	// 1. Setup Routes
	http.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// 2. Start Server
	port := ":8080"
	fmt.Printf("🚀 Server rodando na porta %s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Printf("❌ Erro no servidor: %v\n", err)
	}
}
