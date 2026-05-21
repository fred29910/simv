# 权限模型

> **版本**: 0.1.0 | **最后更新**: 2026-05-21

Simv 采用 **Casbin v3** 作为权限引擎，实现 **三层权限控制模型**：页面级、按钮级、数据级。

---

## 目录

- [三层权限架构](#三层权限架构)
- [Casbin RBAC 模型](#casbin-rbac-模型)
- [页面级权限（PagePermission）](#页面级权限pagepermission)
- [按钮级权限（ButtonPermission）](#按钮级权限buttonpermission)
- [数据级权限（DataPermission）](#数据级权限datapermission)
- [角色与策略管理](#角色与策略管理)
- [常见问题](#常见问题)

---

## 三层权限架构

```
┌─────────────────────────────────────────────────────────────┐
│                    用户请求                                  │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│  第1层：页面级权限（PagePermission 中间件）                   │
│  位置：Gin 中间件链                                           │
│  机制：根据 URL Path + HTTP Method 校验                       │
│  粒度：路由级别                                               │
│  执行时机：每次 HTTP 请求                                      │
├─────────────────────────────────────────────────────────────┤
│  通过 ↓                                                      │
├─────────────────────────────────────────────────────────────┤
│  第2层：按钮级权限（ButtonPermission / PermissionGuard）      │
│  位置：Templ 模板 / React 组件                                 │
│  机制：根据权限编码（如 "user:create"）条件渲染                │
│  粒度：UI 元素级别                                             │
│  执行时机：页面渲染时                                           │
├─────────────────────────────────────────────────────────────┤
│  通过 ↓                                                      │
├─────────────────────────────────────────────────────────────┤
│  第3层：数据级权限（RowFilter / FilterColumns）                │
│  位置：Service 业务逻辑层                                      │
│  机制：SQL 查询注入行级 WHERE 条件 + 列级可见性过滤             │
│  粒度：数据行/列级别                                           │
│  执行时机：数据库查询时                                         │
└─────────────────────────────────────────────────────────────┘
```

---

## Casbin RBAC 模型

### 模型定义

Casbin 使用 RBAC 模型，支持角色继承和资源路径匹配：

```ini
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act, eft

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && regexMatch(r.act, p.act)
```

**关键要素**：

| 元素 | 说明 | 示例 |
|------|------|------|
| `sub` (Subject) | 用户/角色 | `admin`, `user`, `anonymous` |
| `obj` (Object) | 资源路径/编码 | `/dashboard`, `user:create` |
| `act` (Action) | 操作类型 | `read`, `write` |
| `eft` (Effect) | 策略效果 | `allow`, `deny` |

### 策略规则

| 角色 | 资源 | 操作 | 效果 |
|------|------|------|------|
| `admin` | `/dashboard` | `read` | `allow` |
| `admin` | `/admin/*` | `read` | `allow` |
| `admin` | `/admin/*` | `write` | `allow` |
| `admin` | `user:create` | `write` | `allow` |
| `admin` | `user:edit` | `write` | `allow` |
| `admin` | `user:delete` | `write` | `allow` |
| `admin` | `order:view` | `read` | `allow` |
| `admin` | `admin:panel` | `read` | `allow` |
| `user` | `/dashboard` | `read` | `allow` |
| `user` | `order:view` | `read` | `allow` |
| `user` | `user:edit` | `write` | `allow` |
| `anonymous` | `/login` | `read` | `allow` |

**策略规则说明**：
- `keyMatch2` 支持路径通配符匹配（如 `/admin/*` 匹配 `/admin/users`）
- `regexMatch` 支持操作的正则匹配
- 策略通过 GORM Adapter 存储在 `casbin_rule` 表中
- 使用 `deny` 优先级高于 `allow`（用于覆盖拒绝）

---

## 页面级权限（PagePermission）

### 中间件位置

在 Gin 路由组中使用：

```go
admin := protected.Group("")
admin.Use(middleware.PagePermission(enforcer))
{
    admin.GET("/dashboard", pageHandler.Dashboard)
    admin.GET("/admin/users", pageHandler.AdminUsers)
}
```

### 校验逻辑

```go
func PagePermission(enforcer *casbin.Enforcer) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 从 Context 获取用户角色
        roles := GetCurrentUserRoles(c)

        // 2. 判断操作类型（GET = read, 其他 = write）
        act := "read"
        if c.Request.Method != "GET" {
            act = "write"
        }

        // 3. 遍历用户角色进行 Casbin 校验
        for _, role := range roles {
            result, _ := enforcer.Enforce(role, c.Request.URL.Path, act)
            if result {
                c.Next()
                return
            }
        }

        // 4. 检查匿名角色是否有权限（公开路由）
        publicResult, _ := enforcer.Enforce("anonymous", obj, act)
        if publicResult {
            c.Next()
            return
        }

        // 5. 权限不足，返回 403
        //    htmx 请求返回 HTML 片段，AJAX 请求返回 JSON
        abortWithForbidden(c)
    }
}
```

---

## 按钮级权限（ButtonPermission）

### Templ 模板层

**组件式按钮**：

```templ
@components.PrimaryActionButton(permissions, "user:create", "创建用户", "/admin/users/create")
@components.DangerActionButton(permissions, "admin:panel", "管理面板", "/admin/panel")
```

**自定义按钮**：

```templ
@components.ButtonPermission(permissions, "order:edit", "编辑订单", "btn-primary", "/orders/1/edit", false)
```

**导航链接**：

```templ
@components.ActionLink(permissions, "settings:view", "系统设置", "/settings")
```

**导航栏项**：

```templ
@components.NavItem(permissions, "users:view", "用户管理", "/admin/users", "👥")
```

**按钮级权限模板内部逻辑**：

```templ
templ ButtonPermission(permissions map[string]bool, permissionCode string, label string,
                       btnClass string, hxGet string, isDisabled bool) {
    if permissions[permissionCode] {
        if isDisabled {
            <button class="btn { btnClass }" disabled> { label } </button>
        } else {
            <button class="btn { btnClass }"
                hx-get={ hxGet }
                hx-target="#main-content"
                hx-swap="innerHTML">
                { label }
            </button>
        }
    }
}
```

### React 组件层

**PermissionGuard 组件**：

```tsx
// 基础用法（有权限才渲染）
<PermissionGuard code="user:create">
    <button>新增用户</button>
</PermissionGuard>

// 带后备内容
<PermissionGuard code="user:delete" fallback={<span>无权删除</span>}>
    <button>删除用户</button>
</PermissionGuard>

// 禁用模式
<PermissionGuard code="admin:panel" disabled={true}>
    <button>管理面板</button>
</PermissionGuard>

// 多权限校验（任意一个满足即可）
<PermissionGuard codes={['admin:panel', 'settings:view']} mode="any">
    <AdminPanel />
</PermissionGuard>

// 多权限校验（全部满足）
<PermissionGuard codes={['order:view', 'order:edit']} mode="all">
    <OrderManagement />
</PermissionGuard>
```

**usePermission Hook**：

```tsx
function MyComponent() {
    const { hasPermission, hasAnyPermission, isLoading } = usePermission()

    if (isLoading) return <Loading />

    return (
        <div>
            {hasPermission('user:create') && <CreateButton />}
            {hasAnyPermission(['order:view', 'order:edit']) && <OrderSection />}
        </div>
    )
}
```

---

## 数据级权限（DataPermission）

### 数据访问范围（DataScope）

| 角色 | 数据范围 | 说明 |
|------|----------|------|
| `super_admin` | `all` | 全部数据 |
| `admin` | `all` | 全部数据 |
| `dept_manager` | `department` | 本部门数据 |
| `team_lead` | `team` | 本团队数据 |
| 其他角色 | `self` | 仅自己数据 |

### 行级过滤（RowFilter）

```go
func GetOrders(ctx *UserContext) ([]Order, error) {
    // RowFilter 自动注入 WHERE 条件
    query := service.RowFilter(db.Model(&Order{}), ctx, "user_id")
    // 生成 SQL（根据角色）：
    //   admin:       SELECT * FROM orders
    //   dept_manager: SELECT * FROM orders WHERE user_id IN (SELECT ... FROM user_departments WHERE department_id = ?)
    //   user:        SELECT * FROM orders WHERE user_id = 1

    var orders []Order
    query.Find(&orders)
    return orders, nil
}
```

### 列级过滤（FilterColumns）

```go
columns := []service.ColumnConfig{
    {Name: "id"},
    {Name: "username"},
    {Name: "phone", Sensitive: true},         // 敏感字段，仅本人可见
    {Name: "salary", Roles: []string{"admin"}}, // 仅 admin 角色可见
}

visible := service.FilterColumns(roles, columns, isOwner)
// admin 角色: {"id": true, "username": true, "phone": true, "salary": true}
// user 角色:  {"id": true, "username": true, "phone": isOwner}
```

---

## 角色与策略管理

### 新增角色

```go
// 在 Casbin 中注册角色继承关系（如 user 继承自 anonymous）
e.AddGroupingPolicy("user", "anonymous")
```

### 新增策略

```go
e.AddPolicy("editor", "/content/*", "read", "allow")
e.AddPolicy("editor", "/content/*", "write", "allow")
```

### 权限编码规范

```
<资源>:<操作>

示例：
- user:create   — 创建用户
- user:view     — 查看用户
- user:edit     — 编辑用户
- user:delete   — 删除用户
- order:view    — 查看订单
- order:edit    — 编辑订单
- admin:panel   — 访问管理面板
- dashboard:view — 查看仪表盘
- reports:view  — 查看报表中心
- settings:view — 访问系统设置
```

### 默认种子数据

应用首次启动时，会自动写入默认策略（`casbin/initializer.go` 的 `defaultSeed` 函数）。

---

## 常见问题

### Q: 返回 403 Forbidden，但用户应有权限

1. 检查 `casbin_rule` 表中是否存在对应的策略规则
2. 确认用户被分配了正确的角色（`user_roles` 表）
3. 检查角色名称大小写是否匹配（`admin` vs `Admin`）
4. 如果策略使用了通配符（`/admin/*`），确认路径格式正确

### Q: 如何调试权限？

使用 Casbin 的 `EnforceEx` 方法获取详细匹配信息：

```go
allowed, matchedRules, err := e.EnforceEx("admin", "/admin/users", "read")
// allowed: true
// matchedRules: [["admin", "/admin/*", "read", "allow"]]
```

### Q: 如何手动添加/修改策略？

直接操作 `casbin_rule` 表或使用 Casbin API：

```go
e.AddPolicy("admin", "/api/v1/reports", "read", "allow")
e.RemovePolicy("user", "order:edit", "write", "allow")
e.LoadPolicy()  // 重新加载策略
```
