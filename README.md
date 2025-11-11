# ChatMore - 多模型对话对比系统

一个前后端分离的 Go + Vue 项目，可同时与多个 OpenAI 兼容模型对话并比较输出结果，支持 SSE 流式通信、会话记录持久化、JWT 登录。

## 功能特性

- ✅ 多模型并行对话：一次输入，多个兼容 OpenAI API 的模型并行响应
- ✅ 结果对比展示：并排显示各模型返回结果
- ✅ 会话管理：多轮对话记录保存与查询
- ✅ 模型管理：配置多个企业/提供商的模型及密钥
- ✅ 用户系统：用户名+密码登录，JWT 认证
- ✅ 实时流式输出：SSE（Server-Sent Events）通道
- ✅ 统计与监控：模型延迟、成功率、token 消耗汇总
- ✅ Docker 部署：前后端容器化运行

## 技术栈

### 后端
- **语言框架**：Go + Gin
- **数据库**：MySQL + sqlx
- **认证**：JWT (RS256) + bcrypt
- **流式通信**：SSE
- **并发控制**：errgroup + context

### 前端
- **框架**：Vue 3 + TypeScript + Vite
- **UI库**：Naive UI
- **状态管理**：Pinia
- **路由**：Vue Router
- **通信**：Axios + EventSource (SSE)

## 快速开始

### 使用 Docker Compose（推荐）

1. 克隆项目
```bash
git clone <repository-url>
cd ChatMore
```

2. 生成 JWT 密钥
```bash
cd backend
./generate_keys.sh
cd ..
```

3. 配置环境变量
```bash
cp backend/.env.example backend/.env
# 编辑 backend/.env 文件，填入生成的密钥
```

4. 启动服务
```bash
docker-compose up -d
```

5. 访问应用
- 前端：http://localhost:3000
- 后端 API：http://localhost:8080
- 默认管理员账号：admin@chatmore.local / admin123

### 本地开发

#### 后端

```bash
cd backend

# 生成 JWT 密钥
./generate_keys.sh

# 安装依赖
go mod download

# 运行服务
go run cmd/server/main.go
```

#### 前端

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

## 项目结构

```
ChatMore/
├── backend/                 # Go 后端
│   ├── cmd/server/         # 主程序入口
│   ├── internal/
│   │   ├── config/         # 配置管理
│   │   ├── handlers/       # HTTP 处理器
│   │   ├── middleware/     # 中间件
│   │   ├── models/         # 数据模型
│   │   ├── repo/           # 数据访问层
│   │   ├── security/       # 安全工具（JWT、加密）
│   │   ├── service/        # 业务逻辑层
│   │   ├── sse/            # SSE 管理
│   │   └── util/           # 工具函数
│   └── Dockerfile
│
├── frontend/               # Vue 前端
│   ├── src/
│   │   ├── api/            # API 接口
│   │   ├── layouts/        # 布局组件
│   │   ├── router/         # 路由配置
│   │   ├── stores/         # Pinia 状态管理
│   │   ├── utils/          # 工具函数
│   │   ├── views/          # 页面组件
│   │   └── assets/         # 静态资源
│   └── Dockerfile
│
└── docker-compose.yml      # Docker 编排
```

## API 文档

### 认证接口
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/refresh` - 刷新 Token
- `POST /api/auth/logout` - 用户登出
- `GET /api/auth/me` - 获取当前用户信息

### 模型管理
- `GET /api/models` - 获取模型列表
- `POST /api/models` - 添加模型
- `PATCH /api/models/:id` - 更新模型
- `POST /api/models/:id/test` - 测试模型连通性

### 会话管理
- `POST /api/conversations` - 创建会话
- `GET /api/conversations` - 获取会话列表
- `GET /api/conversations/:id` - 获取会话详情
- `POST /api/conversations/:id/messages` - 发送消息
- `GET /api/conversations/:id/messages` - 获取消息历史

### SSE 流
- `POST /streams/ticket` - 获取 SSE 票据
- `GET /streams/turn/:turn_id` - 建立 SSE 连接

### 统计
- `GET /api/stats/usage` - 获取使用统计

## 开发计划

- [x] MVP：登录、会话、多模型并行对话、SSE 流、持久化
- [ ] 模型管理界面优化
- [ ] 统计报表完善
- [ ] 限流与熔断机制
- [ ] RAG 支持（未来）
- [ ] 文件上传（未来）

## 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 许可证

MIT License

## 联系方式

如有问题，请提交 Issue。
