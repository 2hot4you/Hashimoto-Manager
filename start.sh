#!/bin/bash

# 甲功七项可视化工具启动脚本

echo "🏥 启动甲功七项可视化工具..."

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未找到Go环境，请先安装Go 1.21+"
    exit 1
fi

# 检查Node.js环境
if ! command -v node &> /dev/null; then
    echo "❌ 错误: 未找到Node.js环境，请先安装Node.js 18+"
    exit 1
fi

# 检查pnpm或npm
if command -v pnpm &> /dev/null; then
    NPM_CMD="pnpm"
elif command -v npm &> /dev/null; then
    NPM_CMD="npm"
else
    echo "❌ 错误: 未找到npm或pnpm包管理器"
    exit 1
fi

echo "📦 使用包管理器: $NPM_CMD"

# 创建日志目录
mkdir -p logs

# 启动后端服务
echo "🚀 启动后端服务..."
cd backend

# 下载Go依赖
echo "📥 下载Go依赖..."
go mod tidy

# 启动后端服务（后台运行）
echo "🔧 启动Go后端服务 (端口:8080)..."
nohup go run main.go > ../logs/backend.log 2>&1 &
BACKEND_PID=$!
echo $BACKEND_PID > ../logs/backend.pid
echo "✅ 后端服务已启动 (PID: $BACKEND_PID)"

# 等待后端服务启动
echo "⏳ 等待后端服务启动..."
sleep 3

# 检查后端服务是否正常启动
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ 后端服务健康检查通过"
else
    echo "⚠️  后端服务可能未正常启动，请检查日志: logs/backend.log"
fi

# 启动前端服务
echo "🎨 启动前端服务..."
cd ../frontend

# 安装前端依赖
if [ ! -d "node_modules" ]; then
    echo "📥 安装前端依赖..."
    $NPM_CMD install
fi

# 启动前端开发服务器
echo "🔧 启动前端开发服务器 (端口:3000)..."
nohup $NPM_CMD run dev > ../logs/frontend.log 2>&1 &
FRONTEND_PID=$!
echo $FRONTEND_PID > ../logs/frontend.pid
echo "✅ 前端服务已启动 (PID: $FRONTEND_PID)"

cd ..

echo ""
echo "🎉 甲功七项可视化工具启动完成!"
echo ""
echo "📊 应用地址:"
echo "  - 前端界面: http://localhost:3000"
echo "  - 后端API: http://localhost:8080"
echo "  - 健康检查: http://localhost:8080/health"
echo ""
echo "📝 日志文件:"
echo "  - 后端日志: logs/backend.log"
echo "  - 前端日志: logs/frontend.log"
echo ""
echo "🛑 停止服务:"
echo "  - 运行: ./stop.sh"
echo ""
echo "💡 提示: 首次启动可能需要几秒钟时间，请稍等..."

# 等待前端服务启动
sleep 5

# 尝试打开浏览器
if command -v xdg-open &> /dev/null; then
    echo "🌐 正在打开浏览器..."
    xdg-open http://localhost:3000
elif command -v open &> /dev/null; then
    echo "🌐 正在打开浏览器..."
    open http://localhost:3000
else
    echo "💻 请手动在浏览器中打开: http://localhost:3000"
fi
