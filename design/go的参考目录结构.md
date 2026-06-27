一个标准的go后端目录结构是什么样的？
---
在 Go 语言社区中，虽然官方没有强制规定一个死板的目录结构，但随着时间推移，社区（特别是大厂和开源项目）逐渐形成了一套**事实上的标准（De Facto Standard）**。

最广为人知的参考蓝本是 `golang-standards/project-layout`。一个标准、可扩展且符合工程最佳实践的 Go 后端项目目录结构通常如下：

---

## 🚀 标准 Go 后端项目目录树

```text
my-go-backend/
├── cmd/
│   ├── app/
│   │   └── main.go       # 应用程序入口
│   └── cron/
│       └── main.go       # 定时任务等独立可执行文件
├── internal/
│   ├── app/              # 业务逻辑核心
│   │   ├── controller/   # springboot 类比 Controller 或 Handler
│   │   ├── service/      # springboot 类比 Service 或 UseCase
│   │   └── repository/   # springboot 类比 Repository 或 DAO 或Mapper
│   │   └── model/        # springboot 类比 Model 或 Entity 或 POJO
│   └── pkg/              # 内部公共库（不希望被外部项目引用）
│       └── config/       # 配置加载
├── pkg/                  # 外部可引用的公共库（可选）
├── api/                  # API 定义文件（如 Protobuf, OpenAPI/Swagger）
├── configs/              # 配置文件（如 config.yaml, config.tmpl）
├── deployments/          # 部署相关（Docker, Kubernetes, systemd 等）
├── scripts/              # 脚本（编译、数据库迁移等）
├── test/                 # 额外的测试数据和集成测试
├── go.mod                # 依赖管理
├── go.sum
└── README.md

```