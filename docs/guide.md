# 校园实时聊天系统开发指南

本指南概述项目的构建流程与关键逻辑，帮助你快速理解后端（Gin + WebSocket + Redis + MySQL）与前端（React + Vite）的协作方式。

---

## 1. 环境准备与构建

### 1.1 依赖
- Go 1.22+
- Node.js 18+（前端）
- MySQL 8.x、Redis 7.x

### 1.2 初始化
```bash
# 安装 Go 依赖
go mod tidy

# 初始化数据库（MySQL）
mysql -h127.0.0.1 -uvisitor -ppf123456 \
  -e "CREATE DATABASE IF NOT EXISTS mygo DEFAULT CHARACTER SET utf8mb4"

mysql -h127.0.0.1 -uvisitor -ppf123456 mygo \
  < db/migrations/mysql/001_init.sql
# 或者
CHAT_DATABASE_URL=visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local \
go run ./cmd/migrate
```

### 1.3 启动后端
```bash
CHAT_DATABASE_DRIVER=mysql \
CHAT_DATABASE_URL=visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local \
CHAT_REDIS_ADDR=localhost:6379 \
go run ./cmd/api

CHAT_DATABASE_DRIVER=mysql \
CHAT_DATABASE_URL=visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local \
CHAT_REDIS_ADDR=localhost:6379 \
go run ./cmd/ws
```

### 1.4 启动前端
```bash
cd frontend
npm install
VITE_API_BASE=http://localhost:8080 \
VITE_WS_BASE=ws://localhost:8081 \
npm run dev -- --host
```

---

## 2. 关键逻辑概览

### 2.1 WebSocket 集群
- `cmd/ws/main.go`：升级 WebSocket，使用 `ws.Hub` 维护房间/连接。
- `internal/ws/hub.go`：管理 `register/unregister/join/send`，并把消息广播给同房间用户。
- `internal/ws/bridge.go`：订阅 Redis Pub/Sub，把外部节点的消息、已读回执同步到本节点。

### 2.2 消息与回执
- `internal/chat/service.go`：写入数据库 + 广播。
- `internal/chat/mysql_repo.go`：`messages` / `read_receipts` 表持久化。
- `internal/ws/client.go`：收到 `"message"` 消息时调用 `chat.Service.Send`，收到 `"read"` 调用 `chat.Service.Read`。
- 前端 `App.tsx`：收到别人消息后立即触发 `read` 上报；收到 `receipt` 事件更新 UI。

### 2.3 REST API
- `cmd/api/main.go`
  - Gin + CORS 配置，允许本地前端访问。
  - 路由：`/login`、`/history/:room`、`/upload`、`/read`、`/files/*`。
  - `/files/:filename`：直接访问上传后的文件；`/files/by-name/:name` 用于历史数据只保存原始文件名的兼容场景。
- `internal/http/handler.go`
  - `/login`：发放 JWT。
  - `/history/:room`：分页读取 MySQL 中的历史消息。
  - `/upload`：限制 ≤100MB，调用 `storage.LocalService` 保存到 `uploads/`。
  - `/read`：REST 版本的已读上报（与 WebSocket 逻辑一致）。

### 2.4 文件上传
- `internal/storage/storage.go`
  - 将文件保存为 `uploads/<timestamp>_<original_filename>`。
  - 返回 `/files/<timestamp>_<original>` 的 URL，前端直接拼接 API 域名即可访问。

### 2.5 前端 React
- 登录 -> 获取 token -> 加载历史 -> 建立 WebSocket。
- 聊天窗口：文本与文件消息，图片提供缩略图预览。
- 已读逻辑：新消息和历史消息均触发 `read` 上报；UI 上显示 `已读：user1, user2...`。
- `.env` 或命令行参数可切换 API/WS 地址。

---

## 3. Docker 部署（可选）
```bash
docker compose up --build
```
默认启动：
- `mysql`：已包含初始化脚本
- `redis`
- `api`、`ws` 服务

前端可继续在 `frontend/` 运行，也可以自行构建静态资源。

---

## 4. 常见问题
| 问题 | 排查 |
| ---- | ---- |
| CORS 报错 | 确认 `cmd/api/main.go` 中已启用 `AllowAllOrigins`（仅限开发测试）。 |
| 图片 404 | 旧消息只存原始名，需访问 `/files/by-name/<原始名>`；新消息返回 `/files/<timestamp_原始名>`。 |
| `read_receipts` 空 | 需要前端或客户端发送 `"read"` 事件，或调用 `/read` 接口。 |
| 端口占用 | Windows 可执行 `netstat -ano | findstr :8080`，然后 `Stop-Process -Id <PID> -Force`。 |

---

## 5. 扩展建议
- 改用 MinIO / S3：实现 `storage.Service` 接口即可。
- Presence / Typing：扩展 Redis Channel、前端 UI。
- 权限 / 班级管理：在 REST 层增加角色控制。
- 自动化测试：为 `chat.Service`、WS Hub、REST API 编写集成测试。

如需更多帮助，欢迎在此基础上继续提问或扩展。祝开发顺利！

