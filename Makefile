.PHONY: build run test clean fmt vet lint help

# 应用名称
APP_NAME=go_tools
BIN_DIR=bin

# 构建
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/server
	@echo "Build complete: $(BIN_DIR)/$(APP_NAME)"

# 运行
run:
	@go run ./cmd/server

# 测试
test:
	@echo "Running tests..."
	@go test -v ./...

# 测试覆盖率
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# 格式化代码
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# 静态检查
vet:
	@echo "Running go vet..."
	@go vet ./...

# 清理
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html
	@go clean

# 安装依赖
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# 帮助
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  run            - Run the application"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  fmt            - Format code"
	@echo "  vet            - Run go vet"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download and tidy dependencies"
	@echo "  help           - Show this help message"

