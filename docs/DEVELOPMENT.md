# 开发环境搭建与工作流

> **版本**: 0.1.0 | **最后更新**: 2026-05-21

## 目录

- [环境要求](#环境要求)
- [快速开始](#快速开始)
- [项目命令](#项目命令)
- [开发工作流](#开发工作流)
- [后端开发](#后端开发)
- [前端开发](#前端开发)
- [数据库](#数据库)
- [代码规范](#代码规范)
- [常见问题](#常见问题)

---

## 环境要求

| 工具 | 版本 | 说明 |
|------|------|------|
| Go | 1.26.2+ | [下载](https://go.dev/dl/) |
| Node.js | 20+ | [下载](https://nodejs.org/) |
| Docker | 24+ | [下载](https://docs.docker.com/get-docker/) |
| PostgreSQL | 16+ | 可用 Docker 启动 |

---

## 快速开始

### 1. 克隆仓库

```bash
git clone <repo-url>
cd simv
```

### 2. 安装 Go 工具依赖

```bash
make tools
# 安装 templ 和 golangci-lint
```

### 3. 启动数据库

```bash
make db-up
# 启动 PostgreSQL 16 (Docker)
```

### 4. 初始化配置

编辑 `config/config.yaml`，确认数据库连接串正确。开发环境默认使用：

```yaml
database:
  dsn: "host=localhost user=postgres password=postgres dbname=simv port=5432 sslmode=disable"
```

### 5. 启动开发服务器

```bash
make dev
```

该命令同时启动 4 个进程：

| 进程 | 功能 |
|------|------|
| `templ generate -watch` | 监听 `.templ` 文件变化，自动生成 Go 代码 |
| `tailwindcss --watch` | 监听 CSS/模板文件变化，自动编译 Tailwind |
| `vite dev --host` | Vite 开发服务器（React Islands HMR） |
| `go run` | Go 后端服务器（端口 8080） |

### 6. 访问应用

打开浏览器访问 **http://localhost:5173**（Vite 开发服务器代理到 Go 后端）。

---

## 项目命令

| 命令 | 说明 |
|------|------|
| `make dev` | 启动所有开发服务器 |
| `make build` | 构建全量生产版本 |
| `make build-backend` | 构建 Go 后端二进制 |
| `make build-frontend` | 构建 React Islands |
| `make build-css` | 构建 Tailwind CSS |
| `make test` | 运行测试（Go + Vitest） |
| `make lint` | 运行 linters（golangci-lint + tsc） |
| `make clean` | 清理构建产物 |
| `make db-up` | 启动 PostgreSQL |
| `make db-reset` | 重置数据库（删除数据卷） |
| `make docker-up` | 启动全部 Docker 服务 |
| `make docker-down` | 停止全部 Docker 服务 |
| `make templ-gen` | 手动生成 Templ 模板代码 |

---

## 开发工作流

### 分支策略

```
main          ← 生产就绪代码
  └─ develop  ← 日常开发集成分支
       ├─ feature/xxx   ← 新功能
       ├─ bugfix/xxx    ← 缺陷修复
       └─ refactor/xxx  ← 重构
```

### 开发一个新功能

```bash
# 1. 创建功能分支
git checkout -b feature/my-feature develop

# 2. 启动开发环境
make dev

# 3. 编写代码 ...
#    - 后端: backend/internal/
#    - 前端: frontend/src/
#    - 模板: backend/templates/

# 4. 运行测试
make test

# 5. 运行 lint
make lint

# 6. 构建验证
make build

# 7. 提交代码
git add .
git commit -m "feat: add my feature"
```

---

## 后端开发

### 目录结构

```
backend/
├── cmd/server/main.go        # 入口：加载配置 → 初始化 DB → 初始化 Casbin → 启动 Gin
├── internal/
│   ├── config/               # 配置解析（YAML + 环境变量覆盖）
│   ├── handler/              # HTTP 处理器（Gin HandlerFunc）
│   ├── middleware/            # Gin 中间件
│   ├── casbin/               # Casbin 权限引擎
│   ├── model/                # GORM 数据模型
│   ├── service/              # 业务逻辑层
│   ├── crypto/               # 加密工具
│   └── router/               # 路由注册
├── templates/                # Templ 模板
└── static/                   # 编译产物（CSS/JS）
```

### 添加新路由

1. 在 `handler/` 中创建新的 Handler 文件（或添加到现有文件）
2. 在 `router/router.go` 中注册路由
3. 如需权限控制，添加到对应路由组的中间件下

```go
// 示例：添加一个用户列表接口
// backend/internal/handler/user_handler.go
func (h *UserHandler) ListUsers(c *gin.Context) {
    // ...
}

// backend/internal/router/router.go
protected.GET("/api/users", userHandler.ListUsers)
```

### 添加新数据模型

1. 在 `model/` 中定义 GORM 模型结构体
2. 在 `main.go` 的 `autoMigrate()` 中添加自动迁移
3. 如需关联 Casbin 权限，同时配置 Casbin 策略

```go
type Product struct {
    ID    uint   `gorm:"primaryKey"`
    Name  string `gorm:"size:256;not null"`
    Price float64
}
```

### Templ 模板开发

- `.templ` 文件是声明式模板语法
- 修改后自动编译为 `_templ.go`（通过 `templ generate -watch`）
- 使用 `templ.EscapeString()` 对所有用户输入做转义
- 使用 `templ.KV()` 做条件 CSS 类名

```templ
templ MyComponent(name string) {
    <div class={ templ.KV("active", true) }>
        { templ.EscapeString(name) }
    </div>
}
```

---

## 前端开发

### 目录结构

```
frontend/
├── src/
│   ├── main.tsx               # React Islands 引导程序
│   ├── api/client.ts          # 认证 API 客户端
│   ├── components/            # 通用 React 组件
│   │   └── PermissionGuard.tsx
│   ├── hooks/                 # 自定义 Hooks
│   │   └── usePermission.ts
│   └── islands/               # React Islands 组件
│       ├── DataTable.tsx
│       └── RichEditor.tsx
├── index.html                 # Vite 入口 HTML
├── tailwind.config.js         # Tailwind 配置
└── tsconfig.json              # TypeScript 配置
```

### 创建新 React Island

1. 在 `frontend/src/islands/` 下创建组件
2. 在 `frontend/src/main.tsx` 的 `componentRegistry` 中注册
3. 在 Templ 模板中使用 `data-component` 属性挂载

```tsx
// frontend/src/islands/MyWidget.tsx
export function MyWidget({ title }: { title: string }) {
    return <div>{title}</div>
}

// main.tsx
const componentRegistry = {
    MyWidget,
    // ...
}
```

```templ
// dashboard.templ
<div id="my-widget-island"
     data-component="MyWidget"
     data-title="我的组件">
    <div class="react-loading">加载中...</div>
</div>
```

### API 客户端使用

```tsx
import { apiClient } from '../api/client'

// GET 请求
const data = await apiClient('/api/v1/users?page=1')

// POST 请求（自动附加 CSRF Token）
const result = await apiClient('/api/auth/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
    headers: { 'Content-Type': 'application/json' },
})
```

### 权限控制

```tsx
import { PermissionGuard } from '../components/PermissionGuard'

// 有权限才渲染
<PermissionGuard code="user:create">
    <button>新增用户</button>
</PermissionGuard>

// 无权限时显示后备内容
<PermissionGuard code="user:delete" fallback={<span>无权删除</span>}>
    <button>删除用户</button>
</PermissionGuard>

// 多个权限（任意一个满足即可）
<PermissionGuard codes={['admin:panel', 'settings:view']} mode="any">
    <AdminPanel />
</PermissionGuard>
```

---

## 数据库

### 启动 PostgreSQL

```bash
# Docker 方式（推荐）
make db-up

# 连接信息
# Host: localhost
# Port: 5432
# User: postgres
# Password: postgres
# Database: simv
```

### 重置数据库

```bash
make db-reset
# 警告：这会删除所有数据！
```

### GORM 自动迁移

应用启动时自动执行数据库迁移（`main.go` 中的 `autoMigrate`）：

```go
func autoMigrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &model.User{},
        &model.Role{},
        &model.Permission{},
    )
}
```

所有表结构和关联会在启动时自动创建。

---

## 代码规范

### Go

- 使用 `golangci-lint` 静态检查（配置文件见项目根目录）
- 遵循 [Go 官方编码规范](https://go.dev/doc/effective_go)
- 错误处理：始终检查 `err`，不要吞没错误
- 日志：使用标准库 `log` 包

### TypeScript / React

- 严格模式 `strict: true`
- 禁止未使用的局部变量和参数
- 使用函数组件 + Hooks，避免 Class 组件
- React Islands 组件放在 `islands/` 目录下

### Git 提交信息格式

```
<type>: <简短描述>

<可选详细说明>
```

**类型**：
- `feat`: 新功能
- `fix`: 缺陷修复
- `refactor`: 重构
- `docs`: 文档
- `chore`: 维护任务
- `test`: 测试

---

## 常见问题

### Q: Templ 文件修改后没有重新生成

```bash
make templ-gen
```

### Q: 前端页面显示 "加载交互组件中..."

确认 Vite 开发服务器已启动（`make dev` 会自动启动），检查 `react-islands.js` 是否能正确加载。

### Q: 数据库连接失败

- 确认 PostgreSQL 已启动：`docker ps | grep postgres`
- 检查 `config/config.yaml` 中的 DSN 配置
- 如果使用 Docker 数据库，确认端口映射正确

### Q: Tailwind 类名不生效

- 确认 `tailwind.config.js` 的 `content` 配置包含了 `.templ` 和 `.tsx` 文件路径
- 运行 `make build-css` 手动构建一次
- 检查 CSS 类名在安全列表（safelist）中是否需要添加

### Q: 权限相关 403 错误

- 检查 Casbin 策略是否已正确配置（`casbin_rule` 表中是否有策略记录）
- 确认用户角色与策略中的角色名称一致
- 查看 SECURITY_CHECKLIST.md 中的权限部分
