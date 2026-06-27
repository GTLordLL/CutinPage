# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

请使用中文解释。

---

## 项目定位

**CutinPage** — AI Agent 平台，接入 DeepSeek-v4，自研工作流和工具。Phase 1 目标：跑通 AI 聊天功能 Demo。

---

## 技术栈

| 分层 | 技术 | 说明 |
|---|---|---|
| 前端 | Next.js 16 (SSG 导出) + TypeScript 严格模式 + Tailwind CSS 4 | 静态托管 Nginx，0 服务端内存 |
| 后端 | Go (Gin) + GORM | 编译为单二进制，~50MB 内存 |
| 数据库 | PostgreSQL 16 | 用户、会话、消息持久化 |
| 缓存/Session | Redis 7 | 游客限流、会话缓存 |
| 流式传输 | SSE (Server-Sent Events) | 单向推送 AI 回复 |
| 鉴权 | JWT (golang-jwt/jwt/v5) | 注册登录后的身份凭证 |

---

## 常用命令

### 基础设施（项目根目录）

```bash
docker compose up -d          # 启动 PostgreSQL + Redis
docker compose down           # 停止
docker compose ps             # 查看状态
```

### 后端（backend/）

```bash
cd backend
air -c configs/.air.toml      # 热重载开发（:8080）
go fmt ./...                  # 格式化
go vet ./...                  # 静态检查
go test ./...                 # 全部测试
go test -run TestXxx          # 单个测试
go build -o server ./cmd/app     # 构建
```

### 前端（frontend/）

```bash
cd frontend
npm run dev                   # 开发服务器 HMR（:3000）
npm run build                 # 构建 + 静态导出 → out/
npm run lint                  # ESLint
```

---

## 仓库结构（Monorepo）

```
cutin_page/
├── frontend/                 # Next.js SSG
│   ├── src/app/              # App Router 页面
│   ├── public/               # 静态资源
│   ├── next.config.ts        # 输出导出 + API 代理
│   └── package.json
├── backend/                  # Go API
│   ├── cmd/app/              # 入口 main.go
│   ├── internal/
│   │   ├── app/
│   │   │   ├── controller/   # HTTP 处理器
│   │   │   ├── service/      # 业务逻辑
│   │   │   ├── repository/   # 数据访问层
│   │   │   ├── model/        # GORM 模型
│   │   │   └── middleware/   # JWT / 限流中间件
│   │   └── pkg/database/     # DB 连接
│   ├── api/                  # API 协议定义（OpenAPI）
│   ├── configs/              # 配置文件（.env, .air.toml）
│   ├── migrations/           # 数据库迁移
│   ├── test/                 # 集成测试
│   ├── go.mod
│   └── go.sum
├── deploy/
│   ├── nginx/cutin.conf      # Nginx 配置（唯一一份）
│   └── systemd/cutin-api.service  # systemd 单元
├── design/future/            # 设计文档
├── docker-compose.yml        # 本地 PG + Redis
└── CLAUDE.md                 # 本文件
```

---

## 统一 API 响应格式

```json
{
  "code": 200,
  "data": {},
  "msg": ""
}
```

---

## 编码规范

### 必须遵守

- **后端 API 严格 RESTful**
- **TDD 驱动**：先写测试 → 跑红 → 实现 → 跑绿
- **前端只做 SSG 导出**，不写 SSR/Server Actions
- **严禁引入重型第三方依赖**，保持构建产物轻量
- **TypeScript 严格模式**（tsconfig.json strict: true）

### 禁止事项

- ❌ SSR / Server Components 动态渲染
- ❌ Server Actions 表单提交
- ❌ Rewrites/Redirects/Headers 等动态功能（与 SSG 导出冲突）
- ❌ 前端直接操作数据库
- ❌ WebSocket（Phase 1 用 SSE）
- ❌ 重依赖（如 antd, element-plus, 非必要 ORM 插件）

### 命名约定

- Go: 驼峰命名，文件名小写下划线
- TypeScript: PascalCase 组件，camelCase 函数/变量
- 数据库: 表名小写复数，字段小写下划线

---

## 部署架构

```
cloud2 深圳 Debian 13 (2C2G)    ← 主站
  ├── Nginx (apt)
  ├── Go API (systemd :8080)
  ├── PostgreSQL (apt)
  └── Redis (apt)
```

- 开发环境: `localhost:3000` (Next.js → API 代理到 :8080)
- 生产环境: Nginx 反代 `/api/*` 到 Go，其余静态文件直接服务
- AI Worker（cloud1）Demo 阶段暂不部署

## 连接信息（开发）

| 服务 | 地址 | 账号/密码 |
|---|---|---|
| PostgreSQL | `localhost:5432` | `cutin` / `cutin_dev` |
| Redis | `localhost:6379` | 无密码 |
| Go API | `localhost:8080` | — |
| Next.js | `localhost:3000` | — |

---

## 详细设计文档

- `design/future/plan1.md` — Phase 1 实施方案（API 列表、DB Schema、业务规则）
- `design/future/deploy_plan.md` — 部署方案（Docker Compose、systemd、Nginx 配置）
