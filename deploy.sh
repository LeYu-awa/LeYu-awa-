#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}=== ERP 系统部署脚本 ===${NC}"

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$PROJECT_DIR"

REGISTRY="${REGISTRY:-}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
SERVER_USER="${SERVER_USER:-ubuntu}"
SERVER_HOST="${SERVER_HOST:-81.70.252.196}"
SERVER_PATH="${SERVER_PATH:-/home/ubuntu/erp}"

show_usage() {
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -h, --help              显示帮助"
    echo "  -r, --registry REGISTRY Docker镜像仓库地址"
    echo "  -t, --tag TAG           镜像标签 (默认: latest)"
    echo "  -s, --server HOST       服务器地址 (默认: 81.70.252.196)"
    echo "  -u, --user USER         SSH用户 (默认: ubuntu)"
    echo ""
    echo "示例:"
    echo "  $0 -t v1.0.0                    # 本地构建并标记"
    echo "  $0 -r registry.example.com      # 构建并推送到仓库"
    echo "  $0 -s 192.168.1.100 -u deploy  # 部署到指定服务器"
}

while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--help)
            show_usage
            exit 0
            ;;
        -r|--registry)
            REGISTRY="$2"
            shift 2
            ;;
        -t|--tag)
            IMAGE_TAG="$2"
            shift 2
            ;;
        -s|--server)
            SERVER_HOST="$2"
            shift 2
            ;;
        -u|--user)
            SERVER_USER="$2"
            shift 2
            ;;
        *)
            echo -e "${RED}未知选项: $1${NC}"
            show_usage
            exit 1
            ;;
    esac
done

check_command() {
    if ! command -v $1 &> /dev/null; then
        echo -e "${RED}错误: $1 未安装${NC}"
        exit 1
    fi
}

build_images() {
    echo -e "\n${YELLOW}[1/4] 构建后端镜像...${NC}"
    BACKEND_IMAGE="erp-backend:${IMAGE_TAG}"
    docker build -t "$BACKEND_IMAGE" -f Dockerfile .
    echo -e "${GREEN}后端镜像构建完成: $BACKEND_IMAGE${NC}"

    echo -e "\n${YELLOW}[2/4] 构建前端镜像...${NC}"
    FRONTEND_IMAGE="erp-frontend:${IMAGE_TAG}"
    docker build -t "$FRONTEND_IMAGE" -f Dockerfile.frontend .
    echo -e "${GREEN}前端镜像构建完成: $FRONTEND_IMAGE${NC}"
}

push_images() {
    if [[ -z "$REGISTRY" ]]; then
        echo -e "${YELLOW}未设置镜像仓库，跳过推送${NC}"
        return
    fi

    echo -e "\n${YELLOW}[3/4] 推送镜像到仓库...${NC}"
    
    FULL_BACKEND="${REGISTRY}/erp-backend:${IMAGE_TAG}"
    FULL_FRONTEND="${REGISTRY}/erp-frontend:${IMAGE_TAG}"
    
    docker tag "erp-backend:${IMAGE_TAG}" "$FULL_BACKEND"
    docker tag "erp-frontend:${IMAGE_TAG}" "$FULL_FRONTEND"
    
    docker push "$FULL_BACKEND"
    docker push "$FULL_FRONTEND"
    
    echo -e "${GREEN}镜像推送完成${NC}"
}

deploy_to_server() {
    echo -e "\n${YELLOW}[4/4] 部署到服务器...${NC}"
    
    ssh "${SERVER_USER}@${SERVER_HOST}" "mkdir -p ${SERVER_PATH}"
    
    echo "复制部署文件..."
    scp docker-compose.yml "${SERVER_USER}@${SERVER_HOST}:${SERVER_PATH}/"
    scp Dockerfile "${SERVER_USER}@${SERVER_HOST}:${SERVER_PATH}/"
    scp Dockerfile.frontend "${SERVER_USER}@${SERVER_HOST}:${SERVER_PATH}/"
    scp frontend-nginx.conf "${SERVER_USER}@${SERVER_HOST}:${SERVER_PATH}/"
    scp backend/config.yaml "${SERVER_USER}@${SERVER_HOST}:${SERVER_PATH}/"
    
    if [[ -n "$REGISTRY" ]]; then
        SSH_CMD="cd ${SERVER_PATH} && \
            sudo docker compose pull && \
            sudo docker compose up -d"
    else
        echo "本地模式: 请手动在服务器构建镜像"
        SSH_CMD="cd ${SERVER_PATH} && \
            sudo docker compose up -d --build"
    fi
    
    ssh "${SERVER_USER}@${SERVER_HOST}" "$SSH_CMD"
    
    echo -e "${GREEN}部署完成!${NC}"
}

main() {
    check_command docker
    
    if [[ -n "$REGISTRY" || -n "$SERVER_HOST" ]]; then
        build_images
        push_images
        deploy_to_server
    else
        echo -e "${YELLOW}本地构建模式${NC}"
        build_images
        echo -e "\n${GREEN}构建完成!${NC}"
        echo "运行以下命令启动:"
        echo "  cd ${PROJECT_DIR}"
        echo "  docker-compose up -d"
    fi
}

main
