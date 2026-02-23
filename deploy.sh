#!/bin/bash

# Miyu 项目部署脚本
# 构建镜像、启动服务、运行迁移、健康检查

set -e  # 遇到错误时立即退出

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查 Docker 是否运行
check_docker() {
    log_info "检查 Docker 是否运行..."
    if ! docker info > /dev/null 2>&1; then
        log_error "Docker 未运行，请先启动 Docker"
        exit 1
    fi
    log_success "Docker 运行正常"
}

# 检查 docker-compose 是否可用
check_docker_compose() {
    log_info "检查 docker-compose 是否可用..."
    if ! command -v docker-compose &> /dev/null; then
        log_error "docker-compose 未安装"
        exit 1
    fi
    log_success "docker-compose 可用"
}

# 构建镜像
build_images() {
    log_info "构建应用镜像..."
    docker-compose build
    log_success "镜像构建完成"
}

# 启动服务
start_services() {
    log_info "启动所有服务..."
    docker-compose up -d
    log_success "服务启动命令执行完成"
}

# 等待服务就绪
wait_for_services() {
    log_info "等待服务就绪..."
    
    # 等待 PostgreSQL
    log_info "等待 PostgreSQL 启动..."
    for i in {1..30}; do
        if docker-compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; then
            log_success "PostgreSQL 已就绪"
            break
        fi
        if [ $i -eq 30 ]; then
            log_error "PostgreSQL 启动超时"
            exit 1
        fi
        sleep 2
    done
    
    # 等待 Redis
    log_info "等待 Redis 启动..."
    for i in {1..30}; do
        if docker-compose exec -T redis redis-cli ping > /dev/null 2>&1; then
            log_success "Redis 已就绪"
            break
        fi
        if [ $i -eq 30 ]; then
            log_error "Redis 启动超时"
            exit 1
        fi
        sleep 2
    done
    
    # 等待 RabbitMQ
    log_info "等待 RabbitMQ 启动..."
    for i in {1..60}; do
        if docker-compose exec -T rabbitmq rabbitmq-diagnostics ping > /dev/null 2>&1; then
            log_success "RabbitMQ 已就绪"
            break
        fi
        if [ $i -eq 60 ]; then
            log_warning "RabbitMQ 启动超时，但继续部署"
            break
        fi
        sleep 3
    done
    
    # 等待应用启动
    log_info "等待应用服务启动..."
    sleep 10  # 给应用一些启动时间
}

# 运行数据库迁移
run_migrations() {
    log_info "运行数据库迁移..."
    
    # 检查迁移文件是否存在
    if [ ! -f "./migrations/001_initial_schema.sql" ]; then
        log_warning "迁移文件 001_initial_schema.sql 不存在，跳过初始化"
    else
        log_info "运行初始化迁移..."
        docker-compose exec -T postgres psql -U postgres -d miyu -f /docker-entrypoint-initdb.d/001_initial_schema.sql || true
    fi
    
    if [ ! -f "./migrations/002_seed_data.sql" ]; then
        log_warning "种子数据文件 002_seed_data.sql 不存在，跳过种子数据"
    else
        log_info "插入种子数据..."
        docker-compose exec -T postgres psql -U postgres -d miyu -f /docker-entrypoint-initdb.d/002_seed_data.sql || true
    fi
    
    log_success "数据库迁移完成"
}

# 健康检查
health_check() {
    log_info "执行健康检查..."
    
    # 检查应用健康状态
    for i in {1..30}; do
        if curl -s -f http://localhost:8080/api/v1/health > /dev/null 2>&1; then
            log_success "应用健康检查通过"
            
            # 显示健康检查响应
            response=$(curl -s http://localhost:8080/api/v1/health)
            log_info "健康检查响应: $response"
            return 0
        fi
        if [ $i -eq 30 ]; then
            log_error "应用健康检查失败"
            # 显示应用日志用于调试
            log_info "显示应用日志："
            docker-compose logs --tail=50 app
            exit 1
        fi
        sleep 3
    done
}

# 显示服务状态
show_status() {
    log_info "服务状态："
    docker-compose ps
    
    log_info "访问信息："
    echo "  应用地址: http://localhost:8080"
    echo "  健康检查: http://localhost:8080/api/v1/health"
    echo "  RabbitMQ 管理界面: http://localhost:15672 (guest/guest)"
    echo ""
    echo "查看日志: docker-compose logs -f app"
    echo "停止服务: docker-compose down"
}

# 主函数
main() {
    log_info "开始部署 Miyu 项目..."
    
    # 环境检查
    check_docker
    check_docker_compose
    
    # 构建和启动
    build_images
    start_services
    
    # 等待服务就绪
    wait_for_services
    
    # 数据库迁移
    run_migrations
    
    # 健康检查
    health_check
    
    # 显示状态
    show_status
    
    log_success "Miyu 项目部署完成！"
}

# 如果脚本被直接执行（不是被 source）
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi