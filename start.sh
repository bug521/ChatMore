#!/bin/bash

echo "ChatMore - 多模型对话对比系统"
echo "================================"
echo ""

# 检查 Docker 和 Docker Compose
if ! command -v docker &> /dev/null; then
    echo "错误：未安装 Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "错误：未安装 Docker Compose"
    exit 1
fi

echo "步骤 1/4：生成 JWT 密钥..."
cd backend
if [ ! -f ".env" ]; then
    ./generate_keys.sh
    echo "✅ JWT 密钥生成完成"
else
    echo "✅ .env 文件已存在，跳过密钥生成"
fi
cd ..

echo ""
echo "步骤 2/4：创建 Docker 网络..."
docker network create chatmore-network 2>/dev/null || true

echo ""
echo "步骤 3/4：启动服务..."
docker-compose up -d

echo ""
echo "步骤 4/4：等待服务启动..."
sleep 10

echo ""
echo "✅ 启动完成！"
echo ""
echo "📝 服务信息："
echo "   前端地址：http://localhost:3000"
echo "   后端API：http://localhost:8080"
echo "   MySQL端口：3306"
echo ""
echo "👤 默认管理员账号："
echo "   邮箱：admin@chatmore.local"
echo "   密码：admin123"
echo ""
echo "📊 查看日志："
echo "   docker-compose logs -f"
echo ""
echo "🛑 停止服务："
echo "   docker-compose down"
