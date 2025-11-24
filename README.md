# 校园实时聊天工具

使用 **Gin + Gorilla WebSocket + Redis Pub/Sub + MySQL + React** 构建的校园实时沟通平台，覆盖班级群聊/私聊、在线状态、文件分享（≤100MB）、消息已读回执，并支持多节点横向扩展与容器化部署。

---

## 功能亮点

- **实时通信**：WebSocket Hub + Redis Pub/Sub，在多台 WS 节点之间同步消息、已读状态、在线事件。
- **REST 能力**：Gin 提供登录、消息历史、文件上传、已读上报接口，前端或第三方系统可直接调用。
- **存储与扩展**：默认 MySQL，可切换 PostgreSQL；文件存储默认本地 `uploads/`，可替换为 MinIO/S3。
- **容器化部署**：`docker-compose.yml` 一键拉起 `mysql + redis + api + ws`，方便开发联调；生产可扩展至 K8s。
- **React 前端**：内置 Vite + React Demo，支持登录、房间切换、实时消息/文件展示。

---

## 目录结构
```
.
├─cmd/
│  ├─api/        # Gin REST 服务入口
│  ├─ws/         # WebSocket 服务入口
│  └─migrate/    # 一键执行 SQL 迁移（go run ./cmd/migrate）
├─internal/      # 业务逻辑 (auth/chat/http/storage/ws/...)
├─pkg/           # 公共基础设施 (database/logger/redis)
├─db/migrations/ # SQL 脚本（mysql 目录为当前默认）
├─frontend/      # React + Vite 前端
├─uploads/       # 本地文件上传目录
├─docker-compose.yml / Dockerfile.* / env.example
├─go.mod / go.sum
└─README.md
```

---

## 环境变量速览

| 变量 | 说明 | 默认值 |
| ---- | ---- | ------ |
| `CHAT_DATABASE_DRIVER` | 数据库驱动 (`mysql` / `pgx`) | `mysql` |
| `CHAT_DATABASE_URL` | DB 连接串 | `visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local` |
| `CHAT_REDIS_ADDR` | Redis 地址 | `localhost:6379` |
| `CHAT_REDIS_PASSWORD` | Redis 密码 | 空 |
| `CHAT_HTTP_PORT` / `CHAT_WS_PORT` | API / WS 监听端口 | `8080` / `8081` |
| `CHAT_JWT_SECRET` | JWT 签名密钥 | `change-me` |
| `CHAT_STORAGE_PATH` | 文件上传目录 | `./uploads` |
| `VITE_API_BASE` / `VITE_WS_BASE` | 前端调用的 API/WS 地址 | `http://localhost:8080` / `ws://localhost:8081` |

可参考 `env.example` 创建 `.env`。

---

## 数据库初始化（MySQL）

```bash
# 1. 创建数据库（若尚未存在）
mysql -h127.0.0.1 -uvisitor -ppf123456 \
  -e "CREATE DATABASE IF NOT EXISTS mygo DEFAULT CHARACTER SET utf8mb4"

# 2. 导入建表脚本
mysql -h127.0.0.1 -uvisitor -ppf123456 mygo \
  < db/migrations/mysql/001_init.sql

# 或者使用 Go 迁移工具（会读取环境变量并执行上述脚本）
CHAT_DATABASE_URL=visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local \
go run ./cmd/migrate
```

---

## 启动后端服务

```bash
# API（REST + 文件上传）
CHAT_DATABASE_DRIVER=mysql \
CHAT_DATABASE_URL=visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local \
CHAT_REDIS_ADDR=localhost:6379 \
go run ./cmd/api

# WebSocket（房间 Hub）
CHAT_DATABASE_DRIVER=mysql \
CHAT_DATABASE_URL=visitor:pf123456@tcp(127.0.0.1:3306)/mygo?parseTime=true&loc=Local \
CHAT_REDIS_ADDR=localhost:6379 \
go run ./cmd/ws
```

> 开发环境允许所有 CORS 来源；生产环境建议在 `cmd/api/main.go` 收紧 `cors.Config`。

---

## 前端（React + Vite）

```bash
cd frontend
npm install
# --host 允许局域网访问，可根据需要删除
VITE_API_BASE=http://localhost:8080 \
VITE_WS_BASE=ws://localhost:8081 \
npm run dev -- --host
```

浏览器访问 Vite 输出的地址（通常 `http://127.0.0.1:5173`），输入任意用户 ID 登录即可体验。前端会：
1. 调用 `/login` 获取 JWT；
2. 加入默认房间（`class-1`）并加载历史消息；
3. 通过 WebSocket 实时收发文本/文件消息。

---

## REST & WebSocket 接口速查

### REST
| 方法 | 路径 | 说明 | 认证 |
| ---- | ---- | ---- | ---- |
| `POST /login` | 账号 → JWT | 否 |
| `GET /history/:room?limit=` | 房间历史消息 | 是 |
| `POST /upload` | 上传 ≤100MB 文件，返回 URL | 是 |
| `POST /read` | 上报已读状态 | 是 |
| `GET /healthz` | 健康检查 | 否 |

### WebSocket 消息示例
```json
{ "type": "join",    "room_id": "class-1" }
{ "type": "message", "room_id": "class-1", "content": "hello", "msg_type": "text" }
{ "type": "message", "room_id": "class-1", "content": "附件",  "msg_type": "file", "file_url": "..." }
{ "type": "read",    "room_id": "class-1", "message_id": "123456" }
```
服务器广播事件：
```json
{ "type": "message", "payload": { ...chat.Message } }
{ "type": "receipt", "payload": { ...chat.ReadReceipt } }
```

---

## Docker 一键启动

```bash
docker compose up --build
```

该命令会启动：
- `mysql`：默认账号 `chat/chat`，会自动执行 `db/migrations/mysql/001_init.sql`
- `redis`
- `api`、`ws`

前端可继续在本机 `frontend/` 运行，或额外构建独立镜像。

---

## 常见问题

1. **CORS 报错**：确保 API 已使用最新的 `cmd/api/main.go`（默认允许所有来源）。若生产部署，自行限制 `AllowOrigins`。
2. **MySQL 表不存在**：执行 `go run ./cmd/migrate`，或手动导入 `db/migrations/mysql/001_init.sql`。
3. **文件上传权限**：`CHAT_STORAGE_PATH` 目录需具备写权限，容器部署时请挂载 Volume。
4. **Redis 连接失败**：确认 `CHAT_REDIS_ADDR` 可达；在 Docker Compose 中服务名与端口应保持一致。

---

## 下一步可扩展

- 接入真实对象存储（MinIO/S3）：实现 `storage.Service` 接口并替换注入。
- 增加 Presence/Typing 通道：拓展 `internal/ws/bridge.go` 与前端 UI。
- 引入持久消息队列或事件总线，用于消息归档与回放。
- 编写自动化测试与负载脚本，验证多节点顺序与容错能力。

欢迎根据校园业务进行二次开发，如班级管理、作业提醒、告警推送等场景。***

