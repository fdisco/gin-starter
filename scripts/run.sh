#!/bin/bash
# ===========================================
# Gin Starter - 快速编译和启动脚本
# ===========================================

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD_DIR="${PROJECT_ROOT}/build"
APP_NAME="ginstarter"
ENV="dev"

# 显示帮助信息
show_help() {
    echo -e "${BLUE}Usage:${NC} ./run.sh [options]"
    echo ""
    echo "Options:"
    echo "  -e, --env <env>       运行环境: dev 或 prod (默认: dev)"
    echo "  -b, --build-only      仅编译，不运行"
    echo "  -r, --run-only        直接运行（跳过编译）"
    echo "  -d, --docker-deps     启动 Docker 依赖服务 (MySQL, Redis, RabbitMQ, PostgreSQL)"
    echo "  -s, --stop-deps       停止 Docker 依赖服务"
    echo "  -c, --clean           清理编译产物"
    echo "  -h, --help            显示帮助信息"
    echo ""
    echo "Examples:"
    echo "  ./run.sh                    # 编译并运行 (dev 环境)"
    echo "  ./run.sh -e prod            # 编译并运行 (prod 环境)"
    echo "  ./run.sh -d -e dev          # 启动依赖服务，然后编译运行"
    echo "  ./run.sh -b                 # 仅编译"
    echo "  ./run.sh -r -e prod         # 直接使用已编译的二进制运行"
}

# 打印带颜色的消息
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[OK]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 清理编译产物
clean() {
    log_info "Cleaning build artifacts..."
    rm -rf "${BUILD_DIR}"
    rm -f "${PROJECT_ROOT}/${APP_NAME}"
    go clean -cache
    log_success "Clean completed"
}

# 编译项目
build() {
    log_info "Building ${APP_NAME} for ${ENV} environment..."
    
    mkdir -p "${BUILD_DIR}"
    
    local output="${BUILD_DIR}/${APP_NAME}-${ENV}"
    if [ "${ENV}" = "dev" ]; then
        output="${BUILD_DIR}/${APP_NAME}"
    fi
    
    cd "${PROJECT_ROOT}"
    
    # 获取版本信息
    VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "unknown")
    BUILD_TIME=$(date '+%Y-%m-%d %H:%M:%S')
    
    # 编译参数
    LDFLAGS="-X 'main.Version=${VERSION}' -X 'main.BuildTime=${BUILD_TIME}'"
    
    # 执行编译
    if go build -ldflags "${LDFLAGS}" -o "${output}" main.go; then
        log_success "Build successful: ${output}"
        chmod +x "${output}"
        
        # 显示文件大小
        local size=$(ls -lh "${output}" | awk '{ print $5 }')
        log_info "Binary size: ${size}"
    else
        log_error "Build failed"
        exit 1
    fi
}

# 检查配置文件
check_config() {
    local config_file="${PROJECT_ROOT}/config/${ENV}.yaml"
    
    if [ ! -f "${config_file}" ]; then
        log_error "Config file not found: ${config_file}"
        exit 1
    fi
    
    log_success "Config file found: ${config_file}"
    
    # 检查关键配置
    log_info "Checking database configurations..."
    
    # MySQL
    if grep -q "enabled: true" "${config_file}" && grep -A1 "mysql:" "${config_file}" | grep -q "enabled: true"; then
        log_info "  MySQL: ${GREEN}enabled${NC}"
    else
        log_info "  MySQL: ${YELLOW}disabled${NC}"
    fi
    
    # PostgreSQL
    if grep -A1 "postgresql:" "${config_file}" | grep -q "enabled: true"; then
        log_info "  PostgreSQL: ${GREEN}enabled${NC}"
    else
        log_info "  PostgreSQL: ${YELLOW}disabled${NC}"
    fi
    
    # Redis
    if grep -A1 "redis:" "${config_file}" | grep -q "enabled: true"; then
        log_info "  Redis: ${GREEN}enabled${NC}"
    else
        log_info "  Redis: ${YELLOW}disabled${NC}"
    fi
    
    # RabbitMQ
    if grep -A1 "rabbitmq:" "${config_file}" | grep -q "enabled: true"; then
        log_info "  RabbitMQ: ${GREEN}enabled${NC}"
    else
        log_info "  RabbitMQ: ${YELLOW}disabled${NC}"
    fi
}

# 启动 Docker 依赖服务
start_deps() {
    log_info "Starting Docker dependencies..."
    cd "${PROJECT_ROOT}"
    
    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        log_error "docker-compose not found. Please install Docker Compose."
        exit 1
    fi
    
    # 使用 docker compose 或 docker-compose
    if docker compose version &> /dev/null; then
        docker compose -f docker-compose.dev.yml up -d
    else
        docker-compose -f docker-compose.dev.yml up -d
    fi
    
    log_success "Docker dependencies started"
    
    # 等待服务就绪
    log_info "Waiting for services to be ready..."
    sleep 3
    
    # 检查服务健康状态
    local services=("mysql" "redis" "rabbitmq" "postgresql")
    for service in "${services[@]}"; do
        if docker ps | grep -q "ginstarter-${service}-dev"; then
            log_success "  ${service} is running"
        else
            log_warn "  ${service} is not running"
        fi
    done
}

# 停止 Docker 依赖服务
stop_deps() {
    log_info "Stopping Docker dependencies..."
    cd "${PROJECT_ROOT}"
    
    if docker compose version &> /dev/null; then
        docker compose -f docker-compose.dev.yml down
    else
        docker-compose -f docker-compose.dev.yml down
    fi
    
    log_success "Docker dependencies stopped"
}

# 运行应用
run() {
    local binary="${BUILD_DIR}/${APP_NAME}"
    if [ "${ENV}" = "prod" ]; then
        binary="${BUILD_DIR}/${APP_NAME}-${ENV}"
    fi
    
    if [ ! -f "${binary}" ]; then
        log_error "Binary not found: ${binary}"
        log_info "Please run with -b flag to build first"
        exit 1
    fi
    
    log_info "Starting ${APP_NAME} in ${ENV} mode..."
    echo -e "${GREEN}===========================================${NC}"
    
    # 运行应用
    "${binary}" -env="${ENV}"
}

# 主逻辑
main() {
    BUILD_ONLY=false
    RUN_ONLY=false
    DOCKER_DEPS=false
    STOP_DEPS=false
    CLEAN=false
    
    # 解析参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            -e|--env)
                ENV="$2"
                shift 2
                ;;
            -b|--build-only)
                BUILD_ONLY=true
                shift
                ;;
            -r|--run-only)
                RUN_ONLY=true
                shift
                ;;
            -d|--docker-deps)
                DOCKER_DEPS=true
                shift
                ;;
            -s|--stop-deps)
                STOP_DEPS=true
                shift
                ;;
            -c|--clean)
                CLEAN=true
                shift
                ;;
            -h|--help)
                show_help
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    # 执行操作
    if [ "$STOP_DEPS" = true ]; then
        stop_deps
        exit 0
    fi
    
    if [ "$CLEAN" = true ]; then
        clean
        exit 0
    fi
    
    if [ "$DOCKER_DEPS" = true ]; then
        start_deps
    fi
    
    cd "${PROJECT_ROOT}"
    
    # 检查环境
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi
    
    # 显示环境信息
    log_info "Go version: $(go version)"
    log_info "Environment: ${ENV}"
    echo ""
    
    # 编译或运行
    if [ "$RUN_ONLY" = false ]; then
        check_config
        echo ""
        build
        echo ""
    fi
    
    if [ "$BUILD_ONLY" = false ]; then
        run
    fi
}

# 运行主函数
main "$@"
