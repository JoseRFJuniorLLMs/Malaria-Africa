.PHONY: edge cloud clean

# Default target
all: edge cloud

# Build Edge Device Software
edge:
	@echo "🔨 Building Edge Device..."
	go build -o bin/angola-edge ./cmd/edge-device

# Build Cloud API
cloud:
	@echo "☁️  Building Cloud API..."
	go build -o bin/angola-cloud ./cmd/cloud-api

# Run Edge Device
run-edge:
	@echo "🔬 Running Edge Device..."
	go run ./cmd/edge-device/main.go

# Install dependencies
deps:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
