# REST API 参考

> **版本**: 0.1.0 | **最后更新**: 2026-05-21

## 基础信息

- **Base URL**: `http://localhost:8080`（开发环境）
- **Content-Type**: `application/json`（JSON API），`text/html`（SSR 页面）
- **认证方式**: HttpOnly Cookie（`access_token` + `refresh_token`）
- **CSRF 保护**: `X-CSRF-Token` 请求头（非 GET 请求必需）

---

## 目录

- [认证接口](#认证接口)
- [用户接口](#用户接口)
- [页面路由](#页面路由)
- [通用错误](#通用错误)

---

## 认证接口

### POST /api/auth/login

用户登录，返回 JWT Token 对并设置 HttpOnly Cookie。

**请求**:

```json
{
    "username": "admin",
    "password": "password123"
}
```

**成功响应 (200)**:

```json
{
    "message": "登录成功",
    "expires_in": 900
}
```

同时设置以下 HttpOnly Cookie：
| Cookie | 说明 | 有效期 |
|--------|------|--------|
| `access_token` | 短效 JWT 令牌 | 15 分钟（可配） |
| `refresh_token` | 长效刷新令牌 | 7 天（可配） |
| `csrf_token` | CSRF 保护令牌（非 HttpOnly） | 15 分钟 |

**htmx 请求**：当请求头 `HX-Request: true` 时，返回 `HX-Redirect: /dashboard` 头。

**错误响应**:

| 状态码 | 错误码 | 说明 |
|--------|--------|------|
| 400 | `invalid_request` | 请求参数缺失或格式错误 |
| 401 | `invalid_credentials` | 用户名或密码错误 |
| 500 | `token_failed` | Token 生成失败 |

### POST /api/auth/logout

清除认证 Cookie，结束会话。

**成功响应 (200)**:

```json
{
    "message": "已退出登录"
}
```

**htmx 请求**：返回 `HX-Redirect: /login` 头。

### GET /api/auth/me

获取当前登录用户信息。

**请求头**: 需要 Cookie `access_token` 或 `refresh_token`

**成功响应 (200)**:

```json
{
    "user_id": 1,
    "username": "admin",
    "roles": ["admin"],
    "permissions": ["user:view", "user:edit", "order:view"]
}
```

**错误响应**:

| 状态码 | 说明 |
|--------|------|
| 401 | 未登录或 Token 过期 |

### GET /api/auth/permissions

获取当前用户的权限映射表。

**请求头**: 需要 Cookie `access_token` 或 `refresh_token`

**成功响应 (200)**:

```json
{
    "permissions": {
        "user:create": true,
        "user:edit": true,
        "user:delete": false,
        "order:view": true,
        "order:edit": false,
        "admin:panel": false
    }
}
```

**错误响应**:

| 状态码 | 说明 |
|--------|------|
| 401 | 未登录或 Token 过期 |

---

## 页面路由

### GET /login

渲染登录页面（SSR）。如果已登录则重定向到 `/dashboard`。

**响应**: `text/html` — 完整登录页面

### GET /dashboard

渲染仪表盘页面（需认证 + admin 角色）。

**中间件链**: `AuthRequired → CSRFProtection → PagePermission`

**响应**: `text/html` — 包含统计卡片、操作按钮、React Islands（DataTable）

### GET /admin/users

渲染用户管理页面（需认证 + admin 角色）。

**中间件链**: `AuthRequired → CSRFProtection → PagePermission`

**响应**: `text/html` — 使用 Dashboard 模板渲染用户管理界面

---

## 通用错误

### 401 未授权

```json
{
    "error": "unauthorized",
    "message": "请先登录"
}
```

### 403 权限不足

```json
{
    "error": "forbidden",
    "message": "您没有访问此资源的权限"
}
```

htmx 请求返回 HTML 片段：
```html
<div>403 Forbidden: 您没有访问此页面的权限</div>
```

### 429 请求过于频繁

```json
{
    "error": "rate_limit_exceeded",
    "message": "请求过于频繁，请稍后再试"
}
```

### 500 服务端错误

```json
{
    "error": "token_generation_failed"
}
```

---

## 认证流程

### 双 Token 自动轮换流程

```
客户端                            服务端
  |                                 |
  |-- GET /api/auth/me ------------>|  access_token 有效
  |<-- 200 OK, user data ---------- |
  |                                 |
  |-- GET /api/auth/me ------------>|  access_token 过期
  |                                 |  尝试 refresh_token
  |                                 |  ├─ 有效 → 生成新 TokenPair
  |<-- 200 OK + Set-Cookie --------|  └─ 无效 → 401
  |                                 |
  |  所有后续请求自动携带新 Cookie   |
```

### CSRF Token 传递

```
                    Cookie（非 HttpOnly）
  ┌─────────────────── csrf_token ───────────────────────┐
  │                                                       │
  ▼                                                       ▼
浏览器                                              Gin 服务器
  │                                                       │
  │  POST /api/xxx                                         │
  │  Cookie: csrf_token=abc123                            │
  │  X-CSRF-Token: abc123  (请求头)                       │
  │──────────────────────────────────>                     │
  │                                                       │
  │                    比较 csrf_token cookie 值           │
  │                    与 X-CSRF-Token 请求头值           │
  │                    (常量时间比较, 防时序攻击)          │
  │                                                       │
  │<──────────────────────────────────                     │
  │  200 OK 或 403 CSRF mismatch                          │
```

- **htmx**: 自动附加 `X-CSRF-Token`（通过 `htmx.config.headers` 全局配置）
- **React**: `api/client.ts` 自动读取 `csrf_token` Cookie 并附加到非 GET 请求
