# Gin + Templ + React + htmx 安全混合架构设计方案

**Type:** feature

---

## Problem

现代 Web 应用需要在服务端渲染（SSR）的高性能和 SEO 友好性与前端 SPA 的丰富交互体验之间取得平衡。Gin + Templ 提供了高效的 Go 服务端渲染能力，配合 htmx 可以实现轻量级的局部页面刷新；React 则擅长处理复杂的前端交互状态。然而，这两种技术栈如何在**同一项目**中和谐共存、共享身份认证与权限体系、并满足 OWASP 级别的安全要求，目前缺乏成熟的工程化参考方案。

此外，Web 应用普遍需要的**细粒度权限控制**（页面级/按钮级/数据级三层）和**全方位安全防护**（XSS/CSRF/数据加密）在混合架构下的实现复杂度远高于单一技术栈项目，需要一个经过深思熟虑的架构设计方案。

## Expected Behavior

交付一个基于 Gin + Templ + React + htmx 混合架构的安全 Web 项目完整设计方案，包含：

1. 清晰的职责边界划分和集成范式 — Templ SSR 和 React Islands 在同一页面中各司其职
2. 可落地的 RBAC/ABAC 三层权限控制系统（页面/按钮/数据）
3. 覆盖身份认证、CSRF、XSS、数据加密的全方位安全防护方案
4. 可作为项目模板启动的完整骨架代码

## Discussion Summary

经过多轮讨论，确定了以 **SSR-First, React Islands** 为核心理念的架构方向：Gin + Templ + htmx 作为主渲染引擎，React 仅以独立打包的「交互孤岛」形式嵌入到需要复杂交互的特定区域。权限控制采用 **Casbin（页面级+按钮级）+ Service 层手动过滤（数据级）** 的分层策略。安全方面选择全 HttpOnly Cookie 存储双 Token、Cookie-based Double Submit CSRF 防护、`window.__INITIAL_STATE__` 传递初始状态。前端构建采用 Vite + React 独立构建，ORM 选用 GORM。交付物定位为可直接作为项目模板启动的完整骨架项目。

## Chosen Plan

**Plan A: SSR-First, React Islands（完整骨架项目）**：以 Templ + htmx 作为主渲染引擎，Gin 全权负责路由和权限判定，React 仅作为独立打包的「交互孤岛」嵌入到特定区域。权限系统采用 Casbin 处理页面和按钮级控制，数据级权限在 Service 层以手动拼接 WHERE 条件的方式实现。安全体系采用全 HttpOnly Cookie 存储策略、Cookie-based Double Submit CSRF 防护、AES-GCM-256 敏感字段加密。

- **Pros:**
  - 架构清晰单一，没有双路由引擎的复杂性
  - 权限逻辑集中在后端，无法绕过
  - React 可以渐进式引入，不需要一开始就全部重写
  - 安全策略统一：所有请求都经过 Gin 中间件链
  - 全 Cookie 存储天然防御 XSS 窃取 Token

- **Cons:**
  - React 组件与 Templ 页面间的状态同步需要手工桥接
  - 数据级权限手动拼接 WHERE 条件需要严格的代码审查机制，易遗漏
  - React 组件无法直接复用 Templ 的权限上下文，需要额外 API 调用
  - 构建需要维护 Vite 和 Go 两套工具链

- **Implementation Plan:**

  项目分为以下核心模块构建：

  1. **项目骨架与目录结构** — 建立 Go + Vite 混合项目结构，Makefile 统一构建
  2. **数据模型与数据库迁移** — GORM 定义用户、角色、权限、资源表及关联关系，AutoMigrate
  3. **Casbin 权限引擎集成** — 初始化 Casbin Enforcer，定义 RBAC 模型（支持页面/按钮两级资源）
  4. **身份认证系统** — 双 Token 机制（Access 15min + Refresh 7d），全 HttpOnly Cookie 存储，Gin 中间件自动校验和刷新
  5. **CSRF 防护** — Cookie-based Double Submit，htmx 和 React 分别配置自动附加
  6. **权限中间件（页面级）** — Gin 路由组拦截，动态判断用户角色对页面的访问权限
  7. **Templ 按钮级权限** — Casbin 在模板中按权限上下文条件渲染
  8. **React Islands 集成** — Vite 构建独立 JS bundle，Templ 模板通过 `window.__INITIAL_STATE__` 传递状态
  9. **React 权限包装组件** — `<PermissionGuard>` 组件，从 API 获取用户的按钮权限列表
  10. **数据级权限** — Service 层基于用户角色动态拼接 GORM 查询条件
  11. **敏感数据加密** — AES-GCM-256 工具类，GORM 自定义类型（encrypted field）
  12. **安全配置清单与文档** — OWASP 要点总结

  TODO Task List:

  1. `todowrite` 创建项目骨架和目录结构
  2. `todowrite` 实现数据模型定义和数据库迁移（GORM + PostgreSQL DDL）
  3. `todowrite` 实现 Casbin 初始化、RBAC 模型定义、策略管理
  4. `todowrite` 实现双 Token 认证系统（Token 生成、校验、刷新中间件）
  5. `todowrite` 实现 CSRF 防护中间件（Cookie-based Double Submit）
  6. `todowrite` 实现页面级权限拦截中间件
  7. `todowrite` 实现 Templ 按钮级权限控制模板
  8. `todowrite` 配置 Vite + React 独立构建，实现 React Islands 挂载
  9. `todowrite` 实现 React `<PermissionGuard>` 权限包装组件
  10. `todowrite` 实现数据级权限（Service 层动态 WHERE 条件）
  11. `todowrite` 实现 AES-GCM-256 加密工具类及 GORM 自定义类型
  12. `todowrite` 编写安全配置清单和项目 README

- **Risks & Considerations:**
  - **权限遗漏风险**: 数据级权限手动拼接 WHERE 条件是最脆弱的环节。建议通过 Code Review Checklist 强制要求每个数据查询必须走权限 Service 层，禁止在 Handler 中直接使用 GORM
  - **Cookie 大小限制**: 全 Cookie 存储 Token，如果再加上 CSRF Token 和其他 Cookie，可能接近 4KB 浏览器限制。需要控制额外 Cookie 数量，必要时使用 Cookie 压缩
  - **严格隔离要求: React Islands 的 DOM 容器必须与 htmx 管理区域严格隔离，避免 htmx 的 DOM 替换操作意外卸载 React 组件。建议在 Templ 模板中为 React Islands 设置 `hx-preserve` 属性
  - **构建复杂度**: Vite 和 Go 需要两个构建步骤，建议使用 Makefile 统一编排，开发环境使用 `air` + `vite dev` 双进程

## Alternative Plans Considered

### Plan B: Hybrid Router（双路由引擎型）
Gin 统一路由分发，简单页面走 Templ + htmx，复杂模块（如后台管理面板）走独立 React SPA。共享同一个 Auth Cookie 和 RBAC 数据源。
- **Pros:** React 部分可以享受完整 SPA 生态；Templ 和 React 互不干扰
- **Cons:** 架构更重；页面切换体验不一致；需要处理跨子应用的身份状态同步
- **Implementation Summary:** 需要两套前端入口、两套构建配置、以及 Gin 中的路由分发逻辑。React SPA 部分需要独立的路由系统和状态管理
- **Why rejected:** 用户选择了 SSR-First 的渐进增强路径，认为双路由引擎在当前项目规模下过度设计

### Plan C: React-Driven with htmx Augmentation（React 主导型）
React 作为主框架，Gin 作为纯 API 后端，htmx 仅用于简单交互场景替代部分 AJAX。
- **Pros:** React 生态完整；对前端开发者友好；htmx 减少简单 CRUD 的样板代码
- **Cons:** 与 htmx 设计哲学冲突（htmx 旨在替代 JS 而非补充 JS）；React 虚拟 DOM 中嵌入 htmx DOM 片段易产生冲突；权限需要前后端双重维护
- **Implementation Summary:** React Router 全权负责前端路由，Gin 只做 API 后端。htmx 在 React 组件中以 `dangerouslySetInnerHTML` 方式嵌入
- **Why rejected:** 用户认同该方案风险最高，不符合 htmx 的设计初衷，且 SSR-First 路径更适合安全优先的需求

## Change Scope

| 模块 | 描述 | Change Scope |
|------|------|-------------|
| 项目骨架 | Go 模块初始化、目录结构、Makefile、Dockerfile | 新建 |
| 数据模型 | GORM 模型定义、数据库迁移、PostgreSQL DDL | 新建 |
| 认证系统 | 双 Token 生成/校验/刷新、Gin 中间件链 | 新建 |
| CSRF 防护 | Cookie-based Double Submit 中间件 | 新建 |
| Casbin 权限引擎 | 模型定义、策略存储、GORM 适配器集成 | 新建 |
| 页面级权限中间件 | Gin 路由组拦截，动态 403 | 新建 |
| Templ 模板 | 页面模板、组件模板、权限条件渲染 | 新建 |
| React Islands | Vite 构建配置、独立 JS bundle、挂载脚本 | 新建 |
| React 权限组件 | PermissionGuard 包装组件、按钮级控制 | 新建 |
| 数据级权限 | Service 层 WHERE 条件拼接、角色上下文注入 | 新建 |
| 加密工具 | AES-GCM-256 工具类、GORM 自定义类型 | 新建 |
| 安全配置 | OWASP 要点配置清单、CSP 头、安全响应头 | 新建 |
