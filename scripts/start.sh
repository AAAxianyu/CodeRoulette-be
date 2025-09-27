#!/bin/bash

# CodeRoulette Backend 启动脚本

set -e

echo "🚀 启动 CodeRoulette Backend 服务..."

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装，请先安装 Go 1.22+"
    exit 1
fi

# 检查依赖
echo "📦 安装依赖..."
go mod tidy

# 构建所有服务
echo "🔨 构建所有服务..."
go build -o bin/user ./cmd/user
go build -o bin/match ./cmd/match
go build -o bin/battle ./cmd/battle
go build -o bin/problem ./cmd/problem
go build -o bin/report ./cmd/report
go build -o bin/spectator ./cmd/spectator
go build -o bin/gateway ./cmd/gateway

echo "✅ 构建完成"

# 启动服务
echo "🎯 启动服务..."

# 启动网关服务
echo "启动网关服务 (端口 8080)..."
./bin/gateway &
GATEWAY_PID=$!

# 启动用户服务
echo "启动用户服务 (端口 8001)..."
./bin/user &
USER_PID=$!

# 启动匹配服务
echo "启动匹配服务 (端口 8002)..."
./bin/match &
MATCH_PID=$!

# 启动对战服务
echo "启动对战服务 (端口 8003)..."
./bin/battle &
BATTLE_PID=$!

# 启动题目服务
echo "启动题目服务 (端口 8004)..."
./bin/problem &
PROBLEM_PID=$!

# 启动战报服务
echo "启动战报服务 (端口 8005)..."
./bin/report &
REPORT_PID=$!

# 启动观战服务
echo "启动观战服务 (端口 8006)..."
./bin/spectator &
SPECTATOR_PID=$!

echo "🎉 所有服务已启动！"
echo ""
echo "服务地址："
echo "  网关服务: http://localhost:8080"
echo "  用户服务: http://localhost:8001"
echo "  匹配服务: http://localhost:8002"
echo "  对战服务: http://localhost:8003"
echo "  题目服务: http://localhost:8004"
echo "  战报服务: http://localhost:8005"
echo "  观战服务: http://localhost:8006"
echo ""
echo "按 Ctrl+C 停止所有服务"

# 等待用户中断
trap 'echo "🛑 停止所有服务..."; kill $GATEWAY_PID $USER_PID $MATCH_PID $BATTLE_PID $PROBLEM_PID $REPORT_PID $SPECTATOR_PID; exit 0' INT

# 等待所有后台进程
wait









