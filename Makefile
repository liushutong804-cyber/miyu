.PHONY: build test run docker-up docker-down migrate clean help

# 变量定义
APP_NAME := miyu-server
BINARY_PATH := ./bin/$(APP_NAME)
DOCKER_COMPOSE_FILE := docker-compose.yml

# 默认目标
help:
	@echo "Available commands:"
	@echo "  build        - Build the Go binary"
	@echo "  test         - Run all tests"
	@echo "  run          - Run the application locally"
	@echo "  docker-up    - Start all services with Docker Compose"
	@echo "  docker-down  - Stop all services"
	@echo "  migrate      - Run database migrations"
	@echo "  clean        - Clean build artifacts"
	@echo "  help         - Show this help message"

# 构建应用
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p bin
	@go mod tidy
	@CGO_ENABLED=0 go build -o $(BINARY_PATH) ./cmd/server/
	@echo "Build complete: $(BINARY_PATH)"

# 运行测试
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Tests complete. Coverage report: coverage.html"

# 本地运行
run:
	@echo "Starting $(APP_NAME)..."
	@go run ./cmd/server/

# 启动 Docker 服务
docker-up:
	@echo "Starting all services with Docker Compose..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) up -d
	@echo "Services started. Check status with: docker-compose ps"

# 构建并启动 Docker 服务
docker-up-build:
	@echo "Building and starting all services..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) up -d --build
	@echo "Services started."

# 停止 Docker 服务
docker-down:
	@echo "Stopping all services..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) down
	@echo "Services stopped."

# 停止并删除所有数据
docker-down-volumes:
	@echo "Stopping services and removing volumes..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) down -v
	@echo "Services stopped and volumes removed."

# 查看服务状态
docker-status:
	@docker-compose -f $(DOCKER_COMPOSE_FILE) ps

# 查看应用日志
docker-logs:
	@docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f app

# 数据库迁移
migrate:
	@echo "Running database migrations..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U postgres -d miyu -f /docker-entrypoint-initdb.d/001_initial_schema.sql
	@docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U postgres -d miyu -f /docker-entrypoint-initdb.d/002_seed_data.sql
	@echo "Migrations complete."

# 手动连接到数据库
db-connect:
	@docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U postgres -d miyu

# 手动连接到 Redis
redis-connect:
	@docker-compose -f $(DOCKER_COMPOSE_FILE) exec redis redis-cli

# 清理构建产物
clean:
	@echo "Cleaning up..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@docker system prune -f
	@echo "Cleanup complete."

# 代码格式化
fmt:
	@echo "Formatting Go code..."
	@go fmt ./...
	@echo "Formatting complete."

# 代码检查
lint:
	@echo "Running golangci-lint..."
	@golangci-lint run
	@echo "Linting complete."

# 安装开发依赖
dev-deps:
	@echo "Installing development dependencies..."
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Development dependencies installed."

# 全量检查（格式化 + 测试 + 构建）
check: fmt lint test build
	@echo "All checks passed!"

# 开发模式启动（热重载需要额外安装 air）
dev:
	@echo "Starting development server..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found. Install with: go install github.com/cosmtrek/air@latest"; \
		$(MAKE) run; \
	fi