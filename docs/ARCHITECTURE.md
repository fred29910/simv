# Simv 架构总览

> **版本**: 0.1.0 | **最后更新**: 2026-05-21

## 目录

- [项目概述](#项目概述)
- [技术栈](#技术栈)
- [架构模式：SSR-First + React Islands](#架构模式ssr-first--react-islands)
- [项目结构](#项目结构)
- [模块职责](#模块职责)
- [请求生命周期](#请求生命周期)
- [数据流](#数据流)
- [安全架构](#安全架构)
- [部署架构](#部署架构)

---

## 项目概述

Simv（Simple Management View）是一个**面向企业内部管理后台的 Web 应用框架**，采用 **SSR-First（服务端渲染优先）** 架构，配合 **React Islands** 处理复杂交互。核心设计理念：

1. **安全至上**：内置完整的安全机制（CSRF 双提交 Cookie、JWT 双 Token 轮换、Casbin RBAC、AES-GCM 字段加密）
2. **渐进增强**：简单页面用 htmx 服务端渲染，复杂交互用 React Islands 客户端渲染
3. **权限全覆盖**：页面级、按钮级、数据级三层权限控制

---

## 技术栈

| 层级 | 技术 | 用途 |
|------|------|------|
| **编程语言** | Go 1.26.2 | 后端服务 |
| | TypeScript 5.5 | 前端（React Islands） |
| **Web 框架** | Gin 1.12.0 | HTTP 路由与中间件 |
| | Templ 0.3.1020 | Go 服务端模板引擎 |
| **前端** | React 18.3.1 | 复杂交互组件（Islands） |
| | htmx | 服务端驱动的动态更新 |
| | Vite 5.4 | 前端构建工具 |
| | Tailwind CSS 3.4.17 | CSS 工具类框架 |
| **数据库** | PostgreSQL 16 | 关系型数据库 |
| | GORM 1.31.1 | Go ORM 框架 |
| **权限** | Casbin 3.10.0 | RBAC 权限引擎 |
| **安全** | golang-jwt 5.3.1 | JWT 令牌 |
| | AES-256-GCM | 敏感字段加密 |
| **部署** | Docker & docker-compose | 容器化部署 |

---

## 架构模式：SSR-First + React Islands

这是本项目的核心架构决策，结合了传统服务端渲染和现代前端框架的优势。

```
┌─────────────────────────────────────────────────────────────────┐
│                      浏览器 (Browser)                           │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │
│  │  htmx 驱动    │  │  静态 HTML   │  │  React Islands       │  │
│  │  页面片段更新  │  │  首屏渲染     │  │  (DataTable, Editor) │  │
│  └──────┬───────┘  └──────┬───────┘  └──────────┬───────────┘  │
└─────────┼─────────────────┼─────────────────────┼──────────────┘
          │  HX-Request     │  首次页面加载        │  API 请求
          ▼                 ▼                     ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Gin Web 服务器                              │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  中间件链                                                  │   │
│  │  SecurityHeaders → RateLimit → AuthRequired → CSRF →     │   │
│  │  PagePermission → Handler                                 │   │
│  └──────────────────────────────────────────────────────────┘   │
│                     │               │                           │
│          ┌──────────▼───┐   ┌──────▼──────────┐                │
│          │ Templ 模板    │   │  JSON API 响应   │                │
│          │ (SSR HTML)   │   │  (React 消费)    │                │
│          └──────────────┘   └─────────────────┘                │
└─────────────────────────────────────────────────────────────────┘
```

### 设计原则

| 场景 | 渲染方式 | 理由 |
|------|----------|------|
| 页面首屏 / 简单页面 | **Templ SSR** | 更快的 FCP，更好的 SEO，无需 JS |
| 简单交互（表单提交、链接导航） | **htmx** | 无需 JS 框架，服务端驱动，体验好 |
| 复杂交互（数据表格、富文本编辑器） | **React Islands** | 需要客户端状态管理、复杂 DOM 操作 |
| 数据查询 | **REST JSON API** | 前端异步获取，灵活 |

---

## 项目结构

```
simv/
├── backend/                          # Go 后端
│   ├── cmd/server/main.go            # 应用入口点
│   ├── internal/                     # 内部实现
│   │   ├── casbin/                   # Casbin RBAC 引擎
│   │   │   ├── enforcer.go           # 强制执行器创建 & 工具函数
│   │   │   └── initializer.go        # 启动时种子数据
│   │   ├── config/                   # 配置管理
│   │   │   └── config.go             # YAML + 环境变量配置
│   │   ├── crypto/                   # 加密工具
│   │   │   ├── aes.go                # AES-256-GCM 加密/解密
│   │   │   └── sign.go               # HMAC-SHA256 签名/验证
│   │   ├── handler/                  # HTTP 处理器
│   │   │   ├── auth_handler.go       # 认证接口（登录/退出/信息）
│   │   │   └── page_handler.go       # 页面渲染（仪表盘/管理）
│   │   ├── middleware/               # HTTP 中间件
│   │   │   ├── auth.go               # JWT 认证 + Token 轮换
│   │   │   ├── csrf.go               # 双提交 Cookie CSRF 防护
│   │   │   ├── permission.go         # Casbin 权限检查
│   │   │   └── ratelimit.go          # 基于内存的速率限制
│   │   ├── model/                    # GORM 数据模型
│   │   │   ├── user.go               # 用户模型
│   │   │   ├── role.go               # 角色模型
│   │   │   ├── permission.go         # 权限模型
│   │   │   └── user_role.go          # 多对多关联表
│   │   ├── repository/               # 数据访问层（预留）
│   │   ├── router/                   # 路由配置
│   │   │   └── router.go             # 路由注册与中间件绑定
│   │   └── service/                  # 业务逻辑层
│   │       ├── data_permission.go    # 数据级权限（行级/列级过滤）
│   │       └── permission_service.go # 权限服务
│   ├── static/                       # 编译后的静态资源
│   └── templates/                    # Templ 模板
│       ├── components/               # 公共组件（布局/导航/按钮）
│       │   ├── layout.templ          # 页面布局骨架
│       │   ├── navbar.templ          # 导航栏与侧边栏
│       │   ├── button_permission.templ # 权限控制按钮
│       │   └── 403.templ             # 禁止访问页面
│       └── pages/                    # 完整页面
│           ├── dashboard.templ       # 仪表盘页面
│           └── login.templ           # 登录页面
├── frontend/                         # React Islands 前端
│   ├── src/
│   │   ├── api/
│   │   │   └── client.ts             # 认证 API 客户端
│   │   ├── components/
│   │   │   └── PermissionGuard.tsx    # React 权限守卫组件
│   │   ├── hooks/
│   │   │   └── usePermission.ts      # 权限 Hook
│   │   ├── islands/
│   │   │   ├── DataTable.tsx         # 交互式数据表格
│   │   │   └── RichEditor.tsx        # 富文本编辑器
│   │   ├── styles/
│   │   │   └── input.css             # Tailwind 源样式
│   │   └── main.tsx                  # React Islands 引导程序
│   ├── tailwind.config.js            # Tailwind 配置（扫描 Templ + TSX）
│   └── tsconfig.json                 # TypeScript 配置
├── config/
│   └── config.yaml                   # 应用配置（数据库/服务/JWT）
├── deployments/                      # 部署配置
│   ├── docker-compose.yml            # 容器编排（PostgreSQL + App）
│   └── Dockerfile                    # 多阶段构建
├── Makefile                          # 构建/开发命令
└── SECURITY_CHECKLIST.md             # 安全配置清单
```

---

## 模块职责

### 1. 接入层 — `handler` + `middleware`

**中间件链**（按执行顺序）：

```
请求 → SecurityHeaders → RateLimit → AuthRequired → CSRFProtection → PagePermission → Handler → 响应
```

| 中间件 | 职责 | 适用范围 |
|--------|------|----------|
| `SecurityHeaders` | 设置安全响应头（CSP、HSTS、X-Frame-Options 等） | 全局 |
| `RateLimit` | 基于 IP 的速率限制（默认 60 req/min + 10 burst） | 全局 |
| `AuthRequired` | JWT 双 Token 验证，支持 Refresh Token 自动轮换 | 受保护路由组 |
| `CSRFProtection` | 双提交 Cookie 模式校验 | 受保护路由组（非 GET） |
| `PagePermission` | Casbin RBAC 页面级权限检查 | 管理页面路由组 |

### 2. 权限层 — `casbin` + `service`

三层权限模型：

```
┌─────────────────────────────────────────────┐
│  第1层: 页面级 (PagePermission 中间件)       │
│  Gin 中间件, 基于 URL path + HTTP method     │
├─────────────────────────────────────────────┤
│  第2层: 按钮级 (ButtonPermission / Templ)    │
│  Templ 模板条件渲染 / React PermissionGuard  │
├─────────────────────────────────────────────┤
│  第3层: 数据级 (RowFilter / FilterColumns)   │
│  Service 层 GORM 查询注入行级过滤 / 列级屏蔽  │
└─────────────────────────────────────────────┘
```

详细说明见 [PERMISSION.md](PERMISSION.md)。

### 3. 数据层 — `model` + GORM

- **User** ↔ **Role** —— 多对多（`user_roles` 中间表）
- **Role** ↔ **Permission** —— 多对多（`role_permissions` 中间表）
- Casbin 策略存储在 `casbin_rule` 表中（GORM Adapter）

### 4. 加密层 — `crypto`

- **AES-256-GCM**: 对数据库中敏感字段（如手机号）进行可搜索加密
- **HMAC-SHA256**: 对关键传输数据进行签名验证

---

## 请求生命周期

### 场景 A：首次页面加载（SSR）

```
1. 浏览器请求 GET /dashboard
2. SecurityHeaders → RateLimit（通过）
3. AuthRequired 检查 access_token cookie
   ├─ 有效 → 解析 Claims, 注入 context
   ├─ 过期 → 尝试验证 refresh_token
   │   ├─ 有效 → 生成新 TokenPair, 设置 Cookies
   │   └─ 无效 → 返回 401
   └─ 无 Token → 返回 401
4. PagePermission（通过）
5. PageHandler.Dashboard() 渲染 Templ 模板
6. 返回完整 HTML（含 React Islands 挂载点）
7. 浏览器加载 CSS / JS，React Islands 自引导
```

### 场景 B：htmx 交互

```
1. 用户点击 htmx 触发的按钮（如 hx-post="/api/auth/logout"）
2. htmx 自动附加 X-CSRF-Token 头
3. 请求经过完整中间件链
4. 处理器返回 HTML 片段或重定向指令
5. htmx 将响应替换到目标 DOM
```

### 场景 C：React Islands API 调用

```
1. React 组件通过 fetch() 调用 /api/auth/permissions
2. API 客户端自动附加 X-CSRF-Token + credentials: 'include'
3. 请求经过中间件链
4. 处理器返回 JSON 响应
5. React 组件更新本地状态
```

---

## 安全架构

| 领域 | 实现 | 详情 |
|------|------|------|
| **认证** | JWT 双 Token | Access Token（15min）+ Refresh Token（7天），自动轮换 |
| **CSRF** | 双提交 Cookie | `csrf_token` Cookie 与 `X-CSRF-Token` 请求头比对 |
| **XSS** | Templ 自动转义 + DOMPurify | 模板层 `templ.EscapeString()`，富文本 `DOMPurify.sanitize()` |
| **数据加密** | AES-256-GCM | 敏感字段在数据库层面加密存储 |
| **权限** | Casbin RBAC | 三层权限（页面/按钮/数据） |
| **速率限制** | 内存计数器 | 60 req/min + 10 burst 每 IP |
| **安全响应头** | Gin 中间件 | CSP, HSTS, X-Frame-Options, etc. |

完整安全配置清单见 `SECURITY_CHECKLIST.md`。

---

## 部署架构

### 生产环境

```
                        ┌─────────────┐
                        │  反向代理     │
                        │ (Nginx/CDN)  │
                        └──────┬──────┘
                               │
                    ┌──────────▼──────────┐
                    │   Simv App (Go)     │
                    │   (Gin Server)      │
                    │   端口 :8080        │
                    └──────────┬──────────┘
                               │
                    ┌──────────▼──────────┐
                    │   PostgreSQL 16     │
                    │   (Alpine)          │
                    └─────────────────────┘
```

### 开发环境

```
make dev
├─ go tool templ generate -watch    # Templ 自动编译
├─ tailwindcss --watch               # CSS 自动构建
├─ npx vite dev --host               # Vite 开发服务器
└─ go run backend/cmd/server/main.go # Go 热重载
```

详细部署说明见 [DEPLOYMENT.md](DEPLOYMENT.md)（待创建）。

---

## 关键设计决策

### 1. 为什么选择 SSR-First + React Islands？

- **首屏性能**：Templ SSR 比 CSR 快 40-60% 的首屏渲染
- **安全增强**：HTML 在服务端生成，避免客户端模板注入
- **渐进式**：简单页面无需加载 React 包，复杂页面才加载
- **团队协作**：后端可独立完成 80% 的页面，前端聚焦高交互组件

### 2. 为什么选择 Tailwind + 独立 CLI？

- 采用 Tailwind 独立 CLI（Go 二进制），无需 Node.js 即可构建生产 CSS
- 开发模式下 `--watch` 配合 Vite 实现热更新
- 统一扫描 `.templ` 和 `.tsx/.ts` 中的 CSS 类名

### 3. 为什么选择 Casbin v3？

- 支持 RBAC + ABAC 混合模型，灵活度高
- GORM Adapter 自动同步策略到数据库
- v3 新增：批量校验（BatchEnforce）、缓存过（SetExpireTime）
- `EnforceEx` 支持返回匹配规则详情，便于调试
