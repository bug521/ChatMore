# 开发指南

## 开发环境搭建

### 后端开发

1. 安装 Go (版本 >= 1.21)
2. 安装 MySQL (版本 >= 8.0)
3. 生成 JWT 密钥：
```bash
cd backend
./generate_keys.sh
```

4. 配置 `.env` 文件：
```bash
cp .env.example .env
# 编辑 .env 文件中的 MySQL 连接信息
```

5. 安装依赖并运行：
```bash
go mod download
go run cmd/server/main.go
```

### 前端开发

1. 安装 Node.js (版本 >= 18)
2. 安装依赖：
```bash
cd frontend
npm install
```

3. 配置环境变量：
```bash
cp .env.example .env
```

4. 启动开发服务器：
```bash
npm run dev
```

## 数据库迁移

数据库表结构会自动在应用启动时创建。首次启动时会创建所有必要的表，并插入默认管理员账号。

## API 测试

### 使用 curl 测试登录

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@chatmore.local",
    "password": "admin123"
  }'
```

### 使用 curl 创建会话

```bash
curl -X POST http://localhost:8080/api/conversations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>" \
  -d '{
    "title": "测试会话"
  }'
```

## 前端开发指南

### 目录结构

- `src/api/` - API 接口定义
- `src/stores/` - Pinia 状态管理
- `src/views/` - 页面组件
- `src/layouts/` - 布局组件
- `src/router/` - 路由配置

### 添加新页面

1. 在 `src/views/` 下创建组件
2. 在 `src/router/index.ts` 中添加路由
3. 如果需要权限控制，在路由 meta 中设置 `requiresAuth` 或 `requiresAdmin`

### 使用状态管理

```typescript
import { useXXXStore } from '@/stores/xxx'

const store = useXXXStore()

// 获取数据
const data = store.data

// 调用 action
await store.fetchData()
```

### 调用 API

```typescript
import { xxxApi } from '@/api/xxx'

// 调用 API
const response = await xxxApi.someMethod(params)
```

## 后端开发指南

### 项目结构

- `cmd/` - 应用程序入口
- `internal/` - 内部包
  - `handlers/` - HTTP 处理器
  - `service/` - 业务逻辑
  - `repo/` - 数据访问层
  - `models/` - 数据模型
  - `security/` - 安全工具
  - `middleware/` - 中间件
  - `util/` - 工具函数

### 添加新 API

1. 在对应的 handler 文件中添加方法
2. 在 `internal/handlers/handlers.go` 中注册处理器
3. 在 `cmd/server/main.go` 中添加路由

### 添加新数据模型

1. 在 `internal/models/` 下创建模型文件
2. 在 `internal/repo/migrations.go` 中添加迁移 SQL
3. 在对应的 service 中实现业务逻辑

## 测试

### 前端测试

```bash
cd frontend
npm run test
```

### 后端测试

```bash
cd backend
go test ./...
```

## 调试技巧

### 前端调试

1. 使用 Vue DevTools 浏览器扩展
2. 在组件中使用 `console.log` 输出调试信息
3. 使用 VS Code 的 Vue 插件

### 后端调试

1. 使用 `zap` 日志库记录调试信息
2. 使用 VS Code 的 Go 插件进行断点调试
3. 使用 `curl` 或 Postman 测试 API

## 常见问题

### Q: 端口被占用怎么办？

A: 修改 `docker-compose.yml` 中的端口映射，或停止占用端口的服务。

### Q: 数据库连接失败怎么办？

A: 检查 MySQL 服务是否启动，检查 `.env` 文件中的连接信息是否正确。

### Q: JWT 密钥无效怎么办？

A: 重新运行 `./generate_keys.sh` 生成新的密钥，并更新 `.env` 文件。

## 贡献代码

1. 创建功能分支
2. 编写代码和测试
3. 提交 Pull Request

## 性能优化

### 前端优化

1. 使用 `defineAsyncComponent` 懒加载组件
2. 使用 `v-memo` 缓存复杂的渲染结果
3. 启用 gzip 压缩

### 后端优化

1. 使用连接池管理数据库连接
2. 启用 HTTP 响应压缩
3. 合理使用缓存

## 安全建议

1. 不要在代码中硬编码密钥
2. 定期更新依赖包
3. 使用 HTTPS 生产环境
4. 实施适当的 CORS 策略
