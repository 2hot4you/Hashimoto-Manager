#!/bin/bash

# Docker部署脚本

echo "🐳 开始Docker部署甲功七项可视化工具..."

# 检查Docker环境
if ! command -v docker &> /dev/null; then
    echo "❌ 错误: 未找到Docker环境，请先安装Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    echo "❌ 错误: 未找到Docker Compose，请先安装Docker Compose"
    exit 1
fi

# 确定使用的Docker Compose命令
if docker compose version &> /dev/null; then
    DOCKER_COMPOSE="docker compose"
else
    DOCKER_COMPOSE="docker-compose"
fi

echo "📦 使用Docker Compose: $DOCKER_COMPOSE"

# 创建数据目录
mkdir -p data

# 停止现有容器
echo "🛑 停止现有容器..."
$DOCKER_COMPOSE down

# 构建并启动容器
echo "🔨 构建并启动容器..."
$DOCKER_COMPOSE up --build -d

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 10

# 检查服务状态
echo "🔍 检查服务状态..."
$DOCKER_COMPOSE ps

# 健康检查
echo "🏥 执行健康检查..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ 后端服务健康检查通过"
else
    echo "⚠️  后端服务健康检查失败"
    echo "📝 查看后端日志:"
    $DOCKER_COMPOSE logs backend
    exit 1
fi

if curl -s http://localhost/ > /dev/null; then
    echo "✅ 前端服务健康检查通过"
else
    echo "⚠️  前端服务健康检查失败"
    echo "📝 查看前端日志:"
    $DOCKER_COMPOSE logs frontend
    exit 1
fi

echo ""
echo "🎉 Docker部署完成!"
echo ""
echo "📊 应用地址:"
echo "  - 前端界面: http://localhost"
echo "  - 后端API: http://localhost:8080"
echo ""
echo "🔧 管理命令:"
echo "  - 查看日志: $DOCKER_COMPOSE logs -f"
echo "  - 停止服务: $DOCKER_COMPOSE down"
echo "  - 重启服务: $DOCKER_COMPOSE restart"
echo ""
echo "💾 数据存储: ./data/healthy.db"
