Next.js 在项目目录结构上与 Go 或 Java 这种纯后端项目有着本质的区别。Next.js 作为一个**全栈框架**，它的目录结构往往是由框架自身的路由机制（Routing System）主导的。

自 Next.js 13 引入 **App Router** 成为官方推荐标准以来，社区已经沉淀出一套围绕 **App Router + 模块化/分层** 的标准企业级参考结构。

---

## 🚀 标准 Next.js 项目目录树 (App Router 架构)

这是一个兼顾全栈开发、可扩展性且符合 Next.js 官方推荐的最佳实践结构：

```text
my-nextjs-app/
├── src/                      # 推荐：将所有源代码包裹在 src 下
│   ├── app/                  # 核心：Next.js App Router 路由与页面
│   │   ├── api/              # 后端路由：存放 API Routes (BFF 层)
│   │   │   └── users/
│   │   │       └── route.ts  # /api/users 接口
│   │   ├── auth/             # 路由分组：(auth) 括号表示不计入 URL 路径
│   │   │   ├── login/
│   │   │   │   └── page.tsx  # /login 页面
│   │   │   └── layout.tsx    # 登录页专属布局
│   │   ├── dashboard/
│   │   │   └── page.tsx      # /dashboard 页面
│   │   ├── layout.tsx        # 全局根布局 (Root Layout)
│   │   └── page.tsx          # 首页 (/)
│   ├── components/           # 全局公共组件（多页面复用）
│   │   ├── ui/               # 基础原子组件 (如 Button, Input，通常由 Shadcn UI 生成)
│   │   └── forms/            # 复合业务组件
│   ├── hooks/                # 自定义 React Hooks
│   ├── lib/                  # 第三方库初始化配置（如 prisma, supabase, axios 实例）
│   ├── services/             # 业务逻辑/数据请求层 (类似后端的 Service 层)
│   ├── styles/               # 全局样式 (globals.css)
│   └── types/                # TypeScript 类型声明 (.d.ts)
├── public/                   # 静态资源（图片、字体、Favicon，无需编译直接访问）
├── next.config.js            # Next.js 官方配置文件
├── tailwind.config.js        # Tailwind CSS 配置（如果使用）
├── tsconfig.json             # TypeScript 配置
└── package.json

```
