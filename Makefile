.PHONY: help build run deps install-system-deps clean

# Detect Go binary
GO := $(shell which go 2>/dev/null || echo ~/.local/share/mise/installs/go/1.25.6/bin/go)

# Default target
help:
	@echo "Available targets:"
	@echo "  make build              - Build the dashboard application"
	@echo "  make run                - Build and run the dashboard"
	@echo "  make deps               - Install Go dependencies"
	@echo "  make install-system-deps - Install system dependencies (requires sudo)"
	@echo "  make clean              - Remove build artifacts"
	@echo "  make setup              - Complete setup (system deps + Go deps)"
	@echo ""
	@echo "Quick start:"
	@echo "  make setup    # First time setup"
	@echo "  make run      # Build and run the dashboard"

# Build the application
build:
	@echo "Building dashboard..."
	$(GO) build -o dashboard .
	@echo "Build complete! Binary: ./dashboard"

# Install Go dependencies
deps:
	@echo "Installing Go dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies installed!"

# Install system dependencies (Linux only)
install-system-deps:
	@echo "Installing system dependencies..."
	@echo "This requires sudo privileges..."
	sudo apt-get update
	sudo apt-get install -y libgl1-mesa-dev xorg-dev
	@echo "System dependencies installed!"

# Complete setup
setup: install-system-deps deps
	@echo ""
	@echo "Setup complete!"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Get an API key from https://openweathermap.org/api"
	@echo "  2. Create .env file: cp .env.example .env"
	@echo "  3. Add your API key to .env"
	@echo "  4. Run: make run"
	@echo ""
	@echo "Or run without API key (weather widget will show error): make run"

# Build and run
run: build
	@echo "Starting dashboard..."
	./dashboard

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f dashboard
	@echo "Clean complete!"
