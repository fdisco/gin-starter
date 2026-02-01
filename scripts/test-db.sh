#!/bin/bash
# ===========================================
# Gin Starter - 数据库连接测试脚本
# ===========================================

set -e

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV=${1:-dev}

echo "🧪 Testing Database Connections"
echo "=========================="
echo ""

# 测试 MySQL
test_mysql() {
    echo -n "Testing MySQL... "
    if docker exec ginstarter-mysql-dev mysqladmin ping -h localhost -u root -prootpass --silent 2>/dev/null; then
        echo -e "${GREEN}✅ Connected${NC}"
        return 0
    else
        echo -e "${RED}❌ Failed${NC}"
        return 1
    fi
}

# 测试 PostgreSQL
test_postgresql() {
    echo -n "Testing PostgreSQL... "
    if docker exec ginstarter-postgresql-dev pg_isready -U postgres -d testdb >/dev/null 2>&1; then
        echo -e "${GREEN}✅ Connected${NC}"
        return 0
    else
        echo -e "${RED}❌ Failed${NC}"
        return 1
    fi
}

# 测试 Redis
test_redis() {
    echo -n "Testing Redis... "
    if docker exec ginstarter-redis-dev redis-cli ping | grep -q "PONG"; then
        echo -e "${GREEN}✅ Connected${NC}"
        return 0
    else
        echo -e "${RED}❌ Failed${NC}"
        return 1
    fi
}

# 测试 RabbitMQ
test_rabbitmq() {
    echo -n "Testing RabbitMQ... "
    if docker exec ginstarter-rabbitmq-dev rabbitmq-diagnostics -q ping >/dev/null 2>&1; then
        echo -e "${GREEN}✅ Connected${NC}"
        return 0
    else
        echo -e "${RED}❌ Failed${NC}"
        return 1
    fi
}

# 检查容器是否运行
check_container() {
    local name=$1
    docker ps --format "{{.Names}}" | grep -q "${name}"
}

# 主逻辑
cd "${PROJECT_ROOT}"

# 检查配置文件中的启用状态
echo "📋 Checking config: config/${ENV}.yaml"
echo ""

# MySQL
if grep -A1 "^mysql:" "config/${ENV}.yaml" | grep -q "enabled: true"; then
    if check_container "ginstarter-mysql-dev"; then
        test_mysql
    else
        echo -e "MySQL: ${YELLOW}⚠️  Container not running${NC}"
    fi
else
    echo -e "MySQL: ${YELLOW}⏭️  Disabled${NC}"
fi

# PostgreSQL
if grep -A1 "^postgresql:" "config/${ENV}.yaml" | grep -q "enabled: true"; then
    if check_container "ginstarter-postgresql-dev"; then
        test_postgresql
    else
        echo -e "PostgreSQL: ${YELLOW}⚠️  Container not running${NC}"
    fi
else
    echo -e "PostgreSQL: ${YELLOW}⏭️  Disabled${NC}"
fi

# Redis
if grep -A1 "^redis:" "config/${ENV}.yaml" | grep -q "enabled: true"; then
    if check_container "ginstarter-redis-dev"; then
        test_redis
    else
        echo -e "Redis: ${YELLOW}⚠️  Container not running${NC}"
    fi
else
    echo -e "Redis: ${YELLOW}⏭️  Disabled${NC}"
fi

# RabbitMQ
if grep -A1 "^rabbitmq:" "config/${ENV}.yaml" | grep -q "enabled: true"; then
    if check_container "ginstarter-rabbitmq-dev"; then
        test_rabbitmq
    else
        echo -e "RabbitMQ: ${YELLOW}⚠️  Container not running${NC}"
    fi
else
    echo -e "RabbitMQ: ${YELLOW}⏭️  Disabled${NC}"
fi

echo ""
echo "=========================="
echo "✅ Test completed"
