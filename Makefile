# CodeRoulette Backend Makefile

.PHONY: help build run test clean docker-build docker-run migrate seed

# 默认目标
help:
	@echo "CodeRoulette Backend 可用命令:"
	@echo "  build        - 构建所有服务"
	@echo "  run          - 运行所有服务"
	@echo "  test         - 运行测试"
	@echo "  clean        - 清理构建文件"
	@echo "  docker-build - 构建Docker镜像"
	@echo "  docker-run   - 使用Docker Compose运行"
	@echo "  migrate      - 执行数据库迁移"
	@echo "  seed         - 初始化题目数据"
	@echo "  dev          - 开发模式运行"

# 构建所有服务
build:
	@echo "构建所有服务..."
	@go build -o bin/user ./cmd/user
	@go build -o bin/match ./cmd/match
	@go build -o bin/battle ./cmd/battle
	@go build -o bin/problem ./cmd/problem
	@go build -o bin/report ./cmd/report
	@go build -o bin/spectator ./cmd/spectator
	@go build -o bin/gateway ./cmd/gateway
	@echo "构建完成"

# 运行所有服务
run: build
	@echo "启动所有服务..."
	@./bin/gateway &
	@./bin/user &
	@./bin/match &
	@./bin/battle &
	@./bin/problem &
	@./bin/report &
	@./bin/spectator &
	@echo "所有服务已启动"

# 运行测试
test:
	@echo "运行测试..."
	@go test ./...

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf bin/
	@go clean

# 构建Docker镜像
docker-build:
	@echo "构建Docker镜像..."
	@docker build -t coderoulette/gateway:latest -f deployments/docker/Dockerfile .

# 使用Docker Compose运行
docker-run:
	@echo "使用Docker Compose启动服务..."
	@cd deployments/docker && docker-compose up -d

# 停止Docker Compose服务
docker-stop:
	@echo "停止Docker Compose服务..."
	@cd deployments/docker && docker-compose down

# 执行数据库迁移
migrate:
	@echo "执行数据库迁移..."
	@chmod +x scripts/migrate.sh
	@./scripts/migrate.sh up

# 初始化题目数据
seed:
	@echo "初始化题目数据..."
	@go run scripts/seed_problems.go

# 开发模式运行
dev:
	@echo "开发模式运行网关服务..."
	@go run cmd/gateway/main.go

# 安装依赖
deps:
	@echo "安装依赖..."
	@go mod download
	@go mod tidy

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...

# 代码检查
lint:
	@echo "运行代码检查..."
	@golangci-lint run

# 生成API文档
docs:
	@echo "生成API文档..."
	@swag init -g cmd/gateway/main.go -o ./docs

# 运行Kubernetes部署
k8s-deploy:
	@echo "部署到Kubernetes..."
	@kubectl apply -f deployments/k8s/namespace.yaml
	@kubectl apply -f deployments/k8s/configmap.yaml
	@kubectl apply -f deployments/k8s/postgres.yaml
	@kubectl apply -f deployments/k8s/redis.yaml
	@kubectl apply -f deployments/k8s/gateway.yaml

# 停止Kubernetes部署
k8s-stop:
	@echo "停止Kubernetes部署..."
	@kubectl delete -f deployments/k8s/

