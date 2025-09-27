#!/bin/bash

# 数据库迁移脚本
# 使用方法: ./scripts/migrate.sh [up|down|status]

set -e

# 配置
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-password}
DB_NAME=${DB_NAME:-coderoulette}

# 构建迁移工具
echo "构建数据库迁移工具..."
go build -o migrate ./scripts/migrate.go

# 设置数据库连接字符串
export DATABASE_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"

# 执行迁移
case "${1:-up}" in
  "up")
    echo "执行数据库迁移..."
    ./migrate up
    ;;
  "down")
    echo "回滚数据库迁移..."
    ./migrate down
    ;;
  "status")
    echo "检查数据库迁移状态..."
    ./migrate status
    ;;
  *)
    echo "使用方法: $0 [up|down|status]"
    exit 1
    ;;
esac

echo "数据库迁移完成"

