#!/bin/bash
# ===========================================
# Gin Starter - 快速启动脚本
# ===========================================
# 用法: ./start.sh [dev|prod]

set -e

ENV=${1:-dev}
APP_NAME="ginstarter"
BUILD_DIR="./build"

echo "🚀 Gin Starter Quick Start"
echo "=========================="
echo ""

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    exit 1
fi

# 清理旧构建
echo "🧹 Cleaning..."
rm -rf "${BUILD_DIR}"

# 编译
echo "🔨 Building..."
mkdir -p "${BUILD_DIR}"
if ! go build -o "${BUILD_DIR}/${APP_NAME}" main.go; then
    echo "❌ Build failed"
    exit 1
fi
echo "✅ Build successful"

# 检查配置文件
if [ ! -f "config/${ENV}.yaml" ]; then
    echo "❌ Config file not found: config/${ENV}.yaml"
    exit 1
fi
echo "📄 Config: config/${ENV}.yaml"
echo ""

# 显示启用的数据库
echo "📊 Database Status:"
grep -E "^(mysql|postgresql|redis|rabbitmq):" -A1 "config/${ENV}.yaml" | grep -E "(enabled:)" | while read line; do
    if echo "$line" | grep -q "true"; then
        echo "  ✅ $(echo "$line" | grep -oE "^[a-z]+"): enabled"
    else
        echo "  ⚪ $(echo "$line" | grep -oE "^[a-z]+"): disabled"
    fi
done
echo ""

# 运行
echo "🏃 Running..."
echo "=========================="
"${BUILD_DIR}/${APP_NAME}" -env="${ENV}"
