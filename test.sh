#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${YELLOW}=== ERP 系统测试脚本 ===${NC}"

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$PROJECT_DIR"

check_command() {
    if ! command -v $1 &> /dev/null; then
        echo -e "${RED}错误: $1 未安装${NC}"
        exit 1
    fi
}

echo -e "\n${YELLOW}[1/5] 检查依赖...${NC}"
check_command docker
check_command docker-compose

echo -e "\n${YELLOW}[2/5] 清理旧容器...${NC}"
docker-compose down --remove-orphans 2>/dev/null || true

echo -e "\n${YELLOW}[3/5] 构建后端镜像...${NC}"
docker build -t erp-backend:test -f Dockerfile .

echo -e "\n${YELLOW}[4/5] 构建前端镜像...${NC}"
docker build -t erp-frontend:test -f Dockerfile.frontend .

echo -e "\n${YELLOW}[5/5] 启动服务...${NC}"
docker-compose up -d

echo -e "\n${GREEN}=== 服务启动中，等待健康检查...${NC}"
sleep 10

echo -e "\n${YELLOW}=== 检查容器状态 ===${NC}"
docker-compose ps

echo -e "\n${GREEN}=== 测试完成 ===${NC}"
echo "访问地址:"
echo "  - 前端: http://localhost:80"
echo "  - 后端: http://localhost:8080"
echo "  - API:  http://localhost:8080/api/"
echo ""
echo "查看日志: docker-compose logs -f"
echo "停止服务: docker-compose down"
