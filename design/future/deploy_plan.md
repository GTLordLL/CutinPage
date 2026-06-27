# CutinPage — 部署方案

> 状态：已确定 | 日期：2026-06-27

---

## 一、原则

- **开发初期以简单为主**，不过度模拟生产环境
- 本地只用 Docker 跑基础设施（PG + Redis），Go 和 Next.js 宿主机直跑
- Nginx 配置提前写好放仓库，部署时直接 scp 使用
- 生产环境裸机安装，不用 Docker

---

## 二、环境总览

| | 开发环境（本机） | 生产环境 |
|---|---|---|
| **机器** | 本机（资源充足） | cloud2 深圳 Debian 13 (2C2G) |
| **PostgreSQL** | Docker `postgres:16` | apt 裸机安装 |
| **Redis** | Docker `redis:7-alpine` | apt 裸机安装 |
| **Go 后端** | 宿主机 `air` 热重载 | 编译二进制 + systemd |
| **Next.js** | 宿主机 `npm run dev` (HMR) | SSG 构建 → Nginx 静态托管 |
| **Nginx** | 不需要（next dev 自带代理） | apt 裸机安装 |
| **访问方式** | `localhost:3000` | 公网域名 + HTTPS |

---

## 三、本地开发环境

### 3.1 Docker Compose（仅基础设施）

```yaml
# docker-compose.yml — 项目根目录
services:
  postgres:
    image: postgres:16
    container_name: cutin-pg
    ports:
      - "5432:5432"
    environment:
      POSTGRES_USER: cutin
      POSTGRES_PASSWORD: cutin_dev
      POSTGRES_DB: cutin_page
    volumes:
      - pgdata:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    container_name: cutin-redis
    ports:
      - "6379:6379"
    command: redis-server --maxmemory 64mb

volumes:
  pgdata:
```

### 3.2 日常开发命令

```bash
# 1. 启动基础设施
docker compose up -d

# 2. Go 后端（新终端）
cd backend
air              # 热重载，监听 :8080

# 3. 前端（新终端）
cd frontend
npm run dev      # HMR，监听 :3000，自动 rewrite /api/* 到 :8080
```

访问 `http://localhost:3000` 开发，Next.js dev server 自动将 `/api/*` 代理到 Go 后端。

### 3.3 连接信息（开发）

| 服务 | 地址 | 账号/密码 |
|---|---|---|
| PostgreSQL | `localhost:5432` | `cutin` / `cutin_dev` |
| Redis | `localhost:6379` | 无密码 |
| Go API | `localhost:8080` | — |
| Next.js | `localhost:3000` | — |

---

## 四、生产环境部署

### 4.1 服务器分配

```
cloud2 深圳 Debian 13 (2C2G)    ← 主站（长期，包年包月）
  ├── Nginx  (apt)
  ├── Go API (systemd)
  ├── PostgreSQL (apt)
  └── Redis (apt)

cloud1 杭州 Ubuntu 24.04 (2C2G)  ← AI Worker（按需，暂不部署）
  └── Go Agent (systemd)         ← 需要时再上线
```

Demo 阶段只部署 cloud2，cloud1 暂不使用。

### 4.2 cloud2 初始化步骤

```bash
# 1. 更新系统 & 安装基础包
sudo apt update && sudo apt upgrade -y
sudo apt install -y nginx postgresql redis-server certbot python3-certbot-nginx

# 2. 配置 PostgreSQL
# 版本与开发环境对齐（postgresql-16）
sudo -u postgres psql -c "CREATE USER cutin WITH PASSWORD '<生产密码>';"
sudo -u postgres psql -c "CREATE DATABASE cutin_page OWNER cutin;"

# 写入 postgresql.conf 低内存配置（参照 plan1.md §7.2）

# 3. 配置 Redis
# /etc/redis/redis.conf:
#   maxmemory 64mb
#   maxmemory-policy allkeys-lru
sudo systemctl restart redis-server

# 4. 部署 Go 后端
sudo mkdir -p /opt/cutin
sudo useradd -r -s /bin/false cutin

# 本地构建（在项目根目录执行）:
#   cd backend && GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o cutin-api ./cmd/app
# 上传到服务器:
#   scp backend/cutin-api cloud2:/opt/cutin/cutin-api
sudo chmod +x /opt/cutin/cutin-api
sudo chown cutin:cutin /opt/cutin/cutin-api

# 写入 systemd 单元
sudo cp deploy/systemd/cutin-api.service /etc/systemd/system/cutin-api.service
# 编辑替换占位符 <生产密码> <API密钥> <JWT密钥>
sudo systemctl daemon-reload
sudo systemctl enable --now cutin-api

# 5. 部署前端静态文件
sudo mkdir -p /var/www/cutin
# 本地 rsync:
#   rsync -avz frontend/out/ cloud2:/var/www/cutin/

# 6. 配置 Nginx + HTTPS
# scp deploy/nginx/cutin.conf 到 /etc/nginx/sites-available/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d cutin.page -d www.cutin.page
```

### 4.3 systemd 单元

```ini
# deploy/systemd/cutin-api.service
[Unit]
Description=CutinPage API Server
After=network.target postgresql.service redis-server.service

[Service]
Type=simple
User=cutin
Group=cutin
WorkingDirectory=/opt/cutin
ExecStart=/opt/cutin/cutin-api
Restart=on-failure
RestartSec=5

# 环境变量
Environment="DB_HOST=127.0.0.1"
Environment="DB_PORT=5432"
Environment="DB_USER=cutin"
Environment="DB_PASSWORD=<生产密码>"
Environment="DB_NAME=cutin_page"
Environment="REDIS_ADDR=127.0.0.1:6379"
Environment="DEEPSEEK_API_KEY=<API密钥>"
Environment="JWT_SECRET=<JWT密钥>"

# 安全加固
NoNewPrivileges=yes
PrivateTmp=yes

[Install]
WantedBy=multi-user.target
```

### 4.4 Nginx 配置

```nginx
# deploy/nginx/cutin.conf
# ★ Docker 模拟验证和生产裸机共用 ★
# 本地 Docker: upstream backend { server backend:8080; }
# 生产裸机:   upstream backend { server 127.0.0.1:8080; }

upstream backend {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name cutin.page www.cutin.page;

    # 前端静态文件（SSG 构建产物）
    root /var/www/cutin;
    index index.html;

    # API 反向代理
    location /api/ {
        proxy_pass http://backend;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_buffering off;            # SSE 流式响应必须
        proxy_read_timeout 120s;        # AI 调用可能耗时
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # SPA fallback — 前端路由
    location / {
        try_files $uri $uri/ /index.html;
    }

    # 安全头
    add_header X-Frame-Options "DENY" always;
    add_header X-Content-Type-Options "nosniff" always;
}
```

---

## 五、部署工作流

### 5.1 日常部署

```bash
# 1. 构建后端
cd backend
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o cutin-api ./cmd/app
scp cutin-api cloud2:/opt/cutin/cutin-api.new
ssh cloud2 "mv /opt/cutin/cutin-api.new /opt/cutin/cutin-api && systemctl restart cutin-api"

# 2. 构建前端
cd frontend
npm run build                               # 产出 out/
rsync -avz --delete out/ cloud2:/var/www/cutin/
```

### 5.2 部署检查清单

- [ ] `go test ./...` 全部通过
- [ ] `go vet ./...` 无警告
- [ ] `npm run build` 构建成功（无错误）
- [ ] `npm run lint` 无警告
- [ ] 后端二进制 scp 成功
- [ ] 前端静态文件 rsync 成功
- [ ] `ssh cloud2 "systemctl is-active cutin-api"` → active
- [ ] `curl -I https://cutin.page` → 200 OK

### 5.3 回滚

```bash
# 保留上一版二进制
ssh cloud2 "cp /opt/cutin/cutin-api /opt/cutin/cutin-api.bak"

# 部署新版本后出问题，回滚
ssh cloud2 "cp /opt/cutin/cutin-api.bak /opt/cutin/cutin-api && systemctl restart cutin-api"
```

---

## 六、后续优化（暂不实施）

| 项 | 时机 |
|---|---|
| cloud1 AI Worker 上线 | 用户量上升、AI 调用成为瓶颈时 |
| CI/CD（GitHub Actions 自动部署） | 手动部署变得频繁时 |
| Docker 本地模拟完整生产拓扑 | Nginx/网络相关功能开发时 |
| 监控告警（Prometheus + Grafana 或更轻的方案） | 正式上线后 |
| 数据库自动备份到阿里云 OSS | 有真实用户数据后 |
| 日志聚合 | 排查问题困难时 |

---

## 七、仓库文件清单

```
cutin_page/
├── docker-compose.yml              # 本地开发基础设施（PG + Redis）
├── deploy/
│   ├── nginx/
│   │   └── cutin.conf              # Nginx 配置（唯一一份，生产和 Docker 验证共用）
│   └── systemd/
│       └── cutin-api.service       # Go 后端 systemd 单元
└── frontend/
    └── next.config.ts              # 含 API rewrite（dev），output: 'export'（prod）
```
