# CutinPage — Phase 1 实施方案

> 状态：已确定 | 日期：2026-06-26

---

## 一、产品定位

**AI Agent 平台**，接入 DeepSeek-v4，自研工作流和工具。Phase 1 目标：跑通 AI 聊天功能 Demo。

---

## 二、技术栈

| 分层 | 技术 | 说明 |
|---|---|---|
| 前端 | Next.js (SSG 导出) + TypeScript + Tailwind CSS | 静态托管 Nginx，0 服务端内存 |
| 后端 | Go (Gin/Fiber) + GORM | 编译为单二进制，~50MB 内存 |
| 数据库 | PostgreSQL | 用户、会话、消息持久化 |
| 缓存/Session | Redis | 限流、游客会话、热点缓存 |
| 流式传输 | SSE (Server-Sent Events) | 单向推送 AI 回复 |
| 鉴权 | JWT | 注册登录后的身份凭证 |

## 三、部署架构（方案 A）

```
┌─ cloud2 深圳 · Debian 13 (2C2G) ────────┐    ┌─ cloud1 杭州 · Ubuntu 24.04 (2C2G) ────┐
│  主站（包年包月，2027-06-24 到期）         │    │  AI Worker（按量付费，2026-12-24 释放）   │
│                                          │    │                                        │
│  Nginx + Next.js 静态 (~10MB)            │    │  Go Agent 服务 (~100MB)                 │
│  Go 后端 API (~50MB)                     │    │  → 专门跑 DeepSeek-v4 调用              │
│  PostgreSQL 激进低内存 (~200MB)           │◄───│  → Agent 工作流编排                     │
│  Redis (~64MB)                           │公网│  → 长耗时任务处理                       │
│                                          │    │                                        │
│  面用户，处理 CRUD + 页面托管             │    │  仅面主站，异步任务处理                  │
│  系统 354MB + 应用 324MB = 总计 ~678MB   │    │  系统 449MB + Agent 100MB = 总计 ~549MB│
│  可用 ~1.3GiB / 剩余 ~1.0GiB             │    │  可用 ~1.1GiB / 剩余 ~1.1GiB             │
└──────────────────────────────────────────┘    └────────────────────────────────────────────┘
```

- cloud2 ←→ cloud1：公网通信，主站异步调用 AI Worker
- 数据库放在长期服务器（cloud2 包年包月），避免 2026-12 数据迁移
- cloud1 100Mbps 大带宽 → 更适合频繁调用外部 AI API
- cloud1 到期前转为包年包月，或届时将 AI Worker 迁回 cloud2 单机运行

---

## 四、Phase 1 功能范围：AI 聊天

### 4.1 后端 API

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/api/v1/chat` | 发起聊天，返回 SSE 流 |
| `GET` | `/api/v1/conversations` | 当前用户的会话列表 |
| `GET` | `/api/v1/conversations/:id/messages` | 某会话的历史消息 |
| `POST` | `/api/v1/auth/register` | 邮箱注册 |
| `POST` | `/api/v1/auth/login` | 登录，返回 JWT |

中间件层：
- **JWT 鉴权**：保护注册用户接口
- **Redis 限流**：每人每小时 N 次；游客按 IP 限流

### 4.2 数据库 Schema

```sql
users (
  id            UUID PK DEFAULT gen_random_uuid(),
  email         VARCHAR(255) UNIQUE NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  created_at    TIMESTAMP DEFAULT NOW()
)

conversations (
  id            UUID PK DEFAULT gen_random_uuid(),
  user_id       UUID REFERENCES users(id) ON DELETE CASCADE,
  title         VARCHAR(255) DEFAULT '新对话',
  model         VARCHAR(64) DEFAULT 'deepseek-v4',
  created_at    TIMESTAMP DEFAULT NOW()
)

messages (
  id              UUID PK DEFAULT gen_random_uuid(),
  conversation_id UUID REFERENCES conversations(id) ON DELETE CASCADE,
  role            VARCHAR(16) NOT NULL CHECK (role IN ('user', 'assistant', 'system')),
  content         TEXT NOT NULL,
  token_count     INT DEFAULT 0,
  created_at      TIMESTAMP DEFAULT NOW()
)
```

### 4.3 核心业务规则

| 规则 | 实现 |
|---|---|
| **游客聊天** | 可聊 3 轮，计数存在 Redis，1 小时过期；超限后提示注册 |
| **上下文窗口** | 每次 API 调用携带最近 4096 tokens 的历史消息 |
| **System Prompt** | 写死在 Go 代码中，角色定位为 AI 工具助手 |
| **聊天记录** | 全部持久化到 messages 表，支持历史回溯 |
| **会话标题** | 用户第一条消息截取前 30 字作为 conversation.title |

### 4.4 前端页面

| 路由 | 说明 |
|---|---|
| `/` | 首页即聊天界面，ChatGPT 风格极简对话式 |
| `/login` | 登录（模态弹窗也可） |
| `/register` | 注册 |

聊天界面布局：
- 左侧：会话列表（已登录用户可见）
- 右侧：对话区（消息气泡 + 底部输入框）
- 顶部：Logo + 用户头像/登录入口
- 流式输出：AI 回复逐字/逐 token 呈现

---

## 五、开发规范

### 5.1 仓库结构（Monorepo）

```
cutin_page/
├── frontend/          # Next.js SSG
│   ├── src/
│   ├── public/
│   ├── tailwind.config.ts
│   ├── tsconfig.json
│   └── package.json
├── backend/           # Go API
│   ├── cmd/
│   │   └── server/
│   ├── internal/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── model/
│   │   └── service/
│   ├── migrations/
│   ├── go.mod
│   └── go.sum
└── design/            # 设计文档
    └── future/
```

### 5.2 统一 API 响应格式

```json
{
  "code": 200,
  "data": {},
  "msg": ""
}
```

### 5.3 后端命令

```bash
go fmt ./...          # 格式化
go vet ./...          # 静态检查
go test ./...         # 全部测试
go test -run TestXxx  # 单个测试
go build -o server ./cmd/server  # 构建
```

### 5.4 前端命令

```bash
npm run dev           # 开发服务器 (HMR)
npm run build         # 构建 + 静态导出
npm run lint          # ESLint + Prettier
```

### 5.5 编码原则

- 后端 API 严格 RESTful
- 先写测试 → 跑红 → 实现 → 跑绿（TDD 驱动）
- System Prompt 在 Phase 1 硬编码，后续版本迁移到数据库/配置文件
- 前端只做 SSG 导出，不动态 SSR
- 严禁引入重型第三方依赖，保持构建产物轻量

---

## 六、待定/后续阶段

| 项 | 状态 |
|---|---|
| 管理后台（内容管理、用户管理） | Phase 2 |
| Agent 工作流编辑器 | Phase 3+ |
| 工具/插件系统 | Phase 3+ |
| 评论/评价模块 | Phase 2 |
| 用户配额与付费 | Phase 3+ |
| System Prompt 用户自定义 | Phase 2 |
| 邮件验证 | Phase 2 |
| 杭州 AI Worker 正式上线 | 按需 |

---

## 七、运维备忘

### 7.1 服务器基础

- **服务器分配（已修正）**：
  - **cloud2 深圳 Debian 13（包年包月，2027-06-24 到期）** → 主站：Nginx + Go API + PostgreSQL + Redis
  - **cloud1 杭州 Ubuntu 24.04（按量付费，2026-12-24 自动释放）** → AI Worker：Go Agent 服务
  - cloud1 到期前（2026-11 前）**必须转为包年包月**，或提前将 AI Worker 迁回 cloud2 单机运行
- **Swap 必须配置**：2GB 已就绪。物理内存快满时系统将冷数据交换到硬盘，防止 Linux OOM Killer 杀掉数据库或 Web 服务进程。这是 2C2G 的保命底线。
- **Docker 已卸载**：2C2G 环境下直接在宿主机安装比容器化更省内存（Docker 守护进程空闲即占 100-300MB）。需要时可通过阿里云镜像源重装。
- **日志轮转**：Go 日志 + Nginx 日志必须配置轮转，否则数月即可写满 40GB 磁盘。
- **OS 差异注意**：cloud2 是 Debian 13，cloud1 是 Ubuntu 24.04，包管理命令相同（apt）但部分配置文件路径可能不同。

### 7.2 数据库

- PostgreSQL 独占一台机时可宽松配置，合部署时需**激进压参**（目标：<200MB）：
  ```ini
  # postgresql.conf — 2C2G 合部署极限低内存配置
  shared_buffers = 48MB         # 默认 128MB，最低可压到 32MB
  work_mem = 2MB                # 默认 4MB，Demo 查询简单，2MB 够用
  maintenance_work_mem = 16MB   # 默认 64MB，仅 VACUUM/ANALYZE 时使用
  max_connections = 10          # 默认 100，Demo 阶段 10 个连接足够
  effective_cache_size = 256MB  # 操作系统预计可用的文件缓存
  wal_buffers = 2MB             # 默认 ~16MB，减少 WAL 写入缓冲
  max_wal_size = 512MB          # 限制 WAL 文件膨胀
  random_page_cost = 1.1        # SSD 环境，降低随机页访问成本估算
  ```
- 以上配置下 PostgreSQL 基础内存约 **120-180MB**，加上连接开销控制在 200MB 以内。

### 7.3 动静分离（生产环境必须）

- **绝对不要**把图片、视频、大文件直接存在应用服务器上。
- 使用**阿里云 OSS + CDN** 托管所有静态资源（图片、CSS、JS、用户上传文件）。
- 服务器只处理纯文本和 API 请求，2C2G 才能扛住流量。

### 7.4 HTTPS 与网络

- Let's Encrypt + acme.sh（或 Certbot）免费搞定 HTTPS 证书自动续期。
- Nginx 配置 `proxy_buffering off` 以支持 SSE 流式响应。
- Nginx 反向代理超时时间需调大（AI 调用可能耗时 5-30 秒）。

### 7.5 邮件服务

- **不要自建邮局**，浪费内存且维护成本高。
- 对接**阿里云邮件推送**或**腾讯高邮**的免费额度，用于注册验证、通知推送。
- Phase 2 邮件验证阶段再接入。

---

## 八、Claude Code 协作指南

> 以下经验来自实战，旨在让 Claude Code 在这个项目中发挥最大效率。

### 8.1 技术栈选择的 AI 友好性

| 选择 | 对 Claude Code 的好处 |
|---|---|
| **Go 强类型** | 编译器报错精准，Claude 看到错误能"秒修复"，极少写出能编译但逻辑错的代码 |
| **TypeScript 严格模式** | 类型检查是 AI 编码的"安全带"，Claude 利用 TS 类型系统自我纠错 |
| **Tailwind CSS** | 原子化类名，Claude 极其擅长编写，不需在 CSS 文件和组件间来回切换 |
| **Monorepo** | Claude 的跨文件感知能力可以一次性联动修改前后端——"加一个 API，前端对接上"一条指令完成 |

### 8.2 TDD 实战策略

Claude Code 最有效的使用方式不是"帮我写 X 功能"，而是给它明确的 Pass/Fail 信号。

**错误姿势**：
> "帮我写个用户注册功能。"

Claude 写完就收工，可能带着潜藏 bug。

**正确姿势**：
> "先为用户注册功能编写测试用例（包括邮箱重复、密码太短等边界情况），运行测试确保失败；然后实现注册业务逻辑，直到测试全部通过。"

只要 `go test` 或 `npm test` 有明确的通过/失败输出，Claude 能自己在命令行里循环 debug，直到交付正确结果。

### 8.3 CLAUDE.md 的作用

CLAUDE.md 是 Claude Code 在项目中每次启动时自动读取的"行动宪章"。里面要写死：
- 技术栈版本和框架
- 必须遵守的编码规范
- 统一的 API 响应格式
- 禁止事项（如禁止 SSR、禁止引入重型依赖）

内容越具体，Claude 的自主决策越不容易跑偏。
