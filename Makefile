# Makefile for Visual Inventory Editor Prototype

# Default target
.PHONY: default
default: help

# Variables
APP_NAME = visual-inventory-editor
BINARY_NAME = $(APP_NAME)
PROTO_DIR = prototype
BACKEND_DIR = backend
MAIN_FILE = $(BACKEND_DIR)/main.go

# Help target
.PHONY: help
help:
	@echo "Visual Inventory Editor Prototype - Makefile Commands"
	@echo ""
	@echo "Available commands:"
	@echo "  make run            - Запустить сервер"
	@echo "  make build          - Собрать бинарный файл"
	@echo "  make clean          - Очистить собранные файлы"
	@echo "  make clean-data     - Очистить папку data"
	@echo "  make deps           - Установить зависимости"
	@echo "  make test           - Запустить тесты"
	@echo "  make test-with-data - Запустить тесты с подготовкой данных"
	@echo "  make test-data-import - Запустить только тесты импорта данных"
	@echo "  make help           - Показать это сообщение"
	@echo ""

# Run the server
.PHONY: run
run: deps
	@echo "Starting Visual Inventory Editor server..."
	cd $(PROTO_DIR) && go run $(MAIN_FILE)

# Build binary
.PHONY: build
build: deps
	@echo "Building $(BINARY_NAME)..."
	cd $(PROTO_DIR) && go build -o $(BINARY_NAME) $(MAIN_FILE)
	@echo "Binary built: $(BINARY_NAME)"

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	cd $(PROTO_DIR) && go mod tidy

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	@echo "Clean completed"

# Run tests
.PHONY: test
test: deps
	@echo "Running tests..."
	cd $(PROTO_DIR) && go test ./...

# Run tests with data preparation
.PHONY: test-with-data
test-with-data: deps
	@echo "Running tests with data preparation..."
	cd $(PROTO_DIR)/backend && go test ./api -run TestDataImportWorkflow
	cd $(PROTO_DIR)/backend && go test ./...
	./scripts/cleanup_data.sh

# Run only data import tests
.PHONY: test-data-import
test-data-import: deps
	@echo "Running data import tests..."
	cd $(PROTO_DIR)/backend && go test ./api -run TestDataImportWorkflow

# Clean data directory
.PHONY: clean-data
clean-data:
	@echo "Cleaning data directory..."
	./scripts/cleanup_data.sh

# Install dependencies and run
.PHONY: install-run
install-run: deps run

# Build and run
.PHONY: build-run
build-run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_NAME)