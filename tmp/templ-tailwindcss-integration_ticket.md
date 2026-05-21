# Templ Tailwind CSS Integration

**Type:** feature
**Status:** ✅ Implemented

---

## Problem

当前项目（Simv）的前端完全没有 CSS。所有 Templ 模板（`layout.templ`、`login.templ`、`dashboard.templ` 等）引用 `/static/styles.css`，但该文件不存在。React Islands 组件同样没有样式。这导致：

- 所有页面以裸 HTML 渲染，用户体验差
- 每个新组件都需要从头写 CSS，维护成本高
- Templ 端和 React 端的样式各自为政，容易重复开发

## Expected Behavior

- ✅ 引入 Tailwind CSS v3，通过 Go 原生方式集成（Tailwind Standalone CLI）
- ✅ 一套样式方案覆盖 Templ 渲染的 HTML 和 React Islands 组件
- ✅ 现有原始类名通过 `@apply` 在入口 CSS 中组合，保持向后兼容
- ✅ 新组件直接使用 Tailwind 原子类，零手写 CSS
- ✅ 构建流程中自动生成 `styles.css`，部署在 `backend/static/`

## Actual Behavior (Before)

- `styles.css` 文件不存在
- 没有任何样式框架被集成
- 所有 HTML 元素渲染为浏览器默认样式

---

## Discussion Summary

针对项目架构（Go + Templ 服务端渲染 + React Islands 客户端水合 + htmx 部分替换），分析了多种方案。核心结论：Tailwind CLI 是唯一能同时覆盖 Templ 和 React 两端的方式。用户强调是 Go 项目，所以选择 **Tailwind Standalone CLI**（预编译的 Go 单二进制，无需 Node.js），配合 Tailwind v3 和 `@apply` 渐进迁移方案。

## Chosen Plan

**Plan A - Tailwind Standalone CLI（Go 原生）**：已实施。

- **Pros:**
  - ✅ 零 Node.js 运行时依赖
  - ✅ 一套方案覆盖 Templ + React 两端
  - ✅ JIT 引擎精确保留只使用的 CSS，产物极小（19.5KB minified）
  - ✅ `@apply` 允许逐步迁移，不破坏现有类名
  - ✅ 单二进制，CI/CD 集成简单
- **Cons:**
  - 开发时需额外启动 tailwindcss --watch 进程（已集成到 `make dev`）
  - 团队需学习 Tailwind 原子类命名体系

### Implementation Detail

**文件结构：**

| 文件 | 作用 |
|------|------|
| `bin/tailwindcss` | Tailwind Standalone CLI v3.4.17 二进制（自动下载） |
| `frontend/tailwind.config.js` | 配置 content 扫描路径（.templ + .tsx/.ts + input.css） |
| `frontend/src/styles/input.css` | 入口 CSS：@tailwind 指令 + 所有现有语义类名的 @apply 映射 |
| `backend/static/styles.css` | 构建产物（19.5KB minified） |

**构建流程（`make build`）：**
```
build-frontend (Vite) → build-css (Tailwind CLI) → build-backend (Templ + Go)
```
⚠️ 注意：`build-css` 必须在 `build-frontend` 之后，因为 Vite 的 `emptyOutDir: true` 会清空 `backend/static/`。

**Makefile 命令：**

| 命令 | 说明 |
|------|------|
| `make build-css` | 构建 Tailwind CSS（--minify） |
| `make dev-css` | 开发模式，watch 文件变更自动重建 |
| `make dev` | 启动全部开发服务（含 tailwindcss --watch） |
| `make build` | 完整生产构建 |

**已映射的现有类名（`@layer components`）：**

| 模块 | 类名 |
|------|------|
| Layout | `.navbar`, `.nav-brand`, `.nav-menu`, `.nav-user`, `.sidebar`, `.nav-list`, `.nav-item`, `.nav-link`, `.nav-icon`, `.nav-label`, `.footer` |
| Dashboard | `.dashboard`, `.stats-grid`, `.stat-card`, `.action-bar`, `.react-loading` |
| DataTable | `.data-table-container`, `.data-table`, `.table-loading`, `.table-error`, `.pagination` |
| Buttons | `.btn`, `.btn-primary`, `.btn-danger`, `.btn-sm`, `.btn-block`, `.action-link` |
| Login | `.login-page`, `.login-container`, `.form-group`, `.error-message` |
| 403 | `.error-page` |
| RichEditor | `.rich-editor`, `.editor-toolbar`, `.editor-content` |

### Key Decisions

1. **Tailwind Standalone CLI vs npm**：使用独立二进制，零 Node.js 运行时依赖
2. **@apply 策略**：现有类名保留在 Templ/React 中，CSS 入口通过 `@apply` 组合原子类
3. **content 路径基于 CWD**：Standalone CLI 的 content 路径相对于执行目录（项目根），而非配置文件目录
4. **input.css 加入 content**：确保 `@apply` 引用的工具类被 JIT 引擎生成
5. **safelist 配置**：`btn-primary`、`btn-danger` 因为通过变量传递（`btnClass` 参数），需要显式 safelist

### Risks & Considerations

- **动态类名**：Templ 中 `btnClass` 变量传递的类名通过 `safelist` 覆盖。如果将来新增其他动态类名，需要在 `safelist` 中添加。
- **Tailwind v4**：当前使用 v3（v3.4.17）。v4 采用全新配置体系，暂不升级。

## Change Scope

| Module | Description | Change Scope |
|--------|-------------|--------------|
| `bin/tailwindcss` | Tailwind Standalone CLI v3.4.17 二进制 | 新文件 (41MB, gitignored) |
| `frontend/tailwind.config.js` | Tailwind 配置文件 | **新文件** |
| `frontend/src/styles/input.css` | 入口 CSS（@tailwind + @apply） | **新文件** |
| `Makefile` | 新增 build-css/dev-css target，调整 build 顺序 | ~40 行 |
| `backend/static/styles.css` | 构建产物 | 自动生成 (19.5KB) |
| `.gitignore` | 无需改动（bin/ 和 backend/static/ 已在忽略列表） | 无 |
