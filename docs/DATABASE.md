# 数据库表结构与关系

> **版本**: 0.1.0 | **最后更新**: 2026-05-21
> **数据库**: PostgreSQL 16 | **ORM**: GORM 1.31.1

---

## 目录

- [ER 图（文本描述）](#er-图文本描述)
- [表说明](#表说明)
- [表结构详情](#表结构详情)
- [性能建议](#性能建议)
- [迁移指南](#迁移指南)

---

## ER 图（文本描述）

```
┌──────────┐       ┌──────────────┐       ┌──────────────┐
│   User   │       │  UserRole    │       │    Role      │
├──────────┤       ├──────────────┤       ├──────────────┤
│ ID (PK)  │──1:N──│ UserID (PK)  │──N:1──│ ID (PK)      │
│ Username │       │ RoleID (PK)  │       │ Name         │
│ Email    │       │ CreatedAt    │       │ Slug (UK)    │
│ Password │       └──────────────┘       │ Description  │
│ Phone    │                               │ IsSystem     │
│ ...      │                               │ CreatedAt    │
└──────────┘                               │ UpdatedAt    │
                                           └──────┬───────┘
                                                   │ 1:N
                                           ┌──────┴───────┐
                                           │ RolePerm     │
                                           ├──────────────┤
                                           │ RoleID (PK)  │
                                           │ PermID (PK)  │
                           ┌───────────┐   │ CreatedAt    │
                           │ Permission│   └──────┬───────┘
                           ├───────────┤          │ N:1
                           │ ID (PK)   │──────────┘
                           │ Code (UK) │
                           │ Name      │
                           │ ResType   │
                           │ ResPath   │
                           │ IsEnabled │
                           │ CreatedAt │
                           │ UpdatedAt │
                           └───────────┘

┌─────────────────┐
│   casbin_rule   │  ← Casbin v3 策略存储表（GORM Adapter 自动管理）
├─────────────────┤
│ ID (PK)         │
│ ptype           │  ← "p" (policy) 或 "g" (grouping)
│ v0              │  ← p: sub, g: user
│ v1              │  ← p: obj, g: role
│ v2              │  ← p: act
│ v3              │  ← p: eft (allow/deny)
└─────────────────┘
```

---

## 表说明

| 表名 | 类型 | 说明 | 自动迁移 |
|------|------|------|----------|
| `users` | 业务表 | 系统用户账户 | ✅ |
| `roles` | 业务表 | 角色定义 | ✅ |
| `permissions` | 业务表 | 权限编码定义 | ✅ |
| `user_roles` | 关联表 | User ↔ Role 多对多 | ✅ |
| `role_permissions` | 关联表 | Role ↔ Permission 多对多 | ✅ |
| `casbin_rule` | 系统表 | Casbin 策略规则存储 | Casbin GORM Adapter 自动管理 |

---

## 表结构详情

### users

系统用户表。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | `uint` | PK, AUTO_INCREMENT | 主键 |
| `username` | `varchar(64)` | UNIQUE, NOT NULL | 用户名（登录用） |
| `email` | `varchar(128)` | UNIQUE, NOT NULL | 邮箱 |
| `password_hash` | `varchar(256)` | NOT NULL | bcrypt 密码哈希（JSON 序列化时隐藏） |
| `phone` | `varchar(32)` | | 手机号（数据库层面 AES-256-GCM 加密） |
| `display_name` | `varchar(128)` | | 显示名称 |
| `avatar` | `varchar(512)` | | 头像 URL |
| `is_active` | `boolean` | DEFAULT true | 是否启用 |
| `last_login_at` | `timestamp` | | 最后登录时间 |
| `created_at` | `timestamp` | NOT NULL | 创建时间 |
| `updated_at` | `timestamp` | NOT NULL | 更新时间 |
| `deleted_at` | `timestamp` | INDEX | 软删除（GORM 软删除） |

**索引**：
- `idx_users_username` — UNIQUE
- `idx_users_email` — UNIQUE
- `idx_users_deleted_at`

**关联**：
- `Roles` — `many2many:user_roles`

### roles

角色定义表。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | `uint` | PK, AUTO_INCREMENT | 主键 |
| `name` | `varchar(64)` | UNIQUE, NOT NULL | 角色显示名称 |
| `slug` | `varchar(64)` | UNIQUE, NOT NULL | 角色标识符（用于 Casbin 策略匹配） |
| `description` | `varchar(256)` | | 角色描述 |
| `is_system` | `boolean` | DEFAULT false | 系统内置角色（不可删除） |
| `created_at` | `timestamp` | NOT NULL | 创建时间 |
| `updated_at` | `timestamp` | NOT NULL | 更新时间 |

**索引**：
- `idx_roles_name` — UNIQUE
- `idx_roles_slug` — UNIQUE

**关联**：
- `Users` — `many2many:user_roles`
- `Permissions` — `many2many:role_permissions`

### permissions

权限编码定义表。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | `uint` | PK, AUTO_INCREMENT | 主键 |
| `name` | `varchar(128)` | NOT NULL | 权限名称（如 "创建用户"） |
| `code` | `varchar(128)` | UNIQUE, NOT NULL | 权限编码（如 "user:create"） |
| `description` | `varchar(256)` | | 权限描述 |
| `resource_type` | `varchar(32)` | NOT NULL, DEFAULT 'page' | 资源类型：`page`/`button`/`api`/`data` |
| `resource_path` | `varchar(256)` | | 资源路径（如 "/admin/users"） |
| `is_enabled` | `boolean` | DEFAULT true | 是否启用 |
| `created_at` | `timestamp` | NOT NULL | 创建时间 |
| `updated_at` | `timestamp` | NOT NULL | 更新时间 |

**索引**：
- `idx_permissions_code` — UNIQUE

**关联**：
- `Roles` — `many2many:role_permissions`

**资源类型枚举**：

| 类型 | 说明 | 示例 |
|------|------|------|
| `page` | 页面级权限 | `/dashboard`, `/admin/users` |
| `button` | 按钮级权限 | `user:create`, `order:edit` |
| `api` | API 级权限 | `POST /api/v1/users` |
| `data` | 数据级权限 | `order:view_all` |

### user_roles

User ↔ Role 多对多关联表。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `user_id` | `uint` | PK | 用户 ID |
| `role_id` | `uint` | PK | 角色 ID |
| `created_at` | `timestamp` | NOT NULL | 创建时间 |

**外键**：
- `user_id` → `users(id)`
- `role_id` → `roles(id)`

### role_permissions

Role ↔ Permission 多对多关联表。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `role_id` | `uint` | PK | 角色 ID |
| `permission_id` | `uint` | PK | 权限 ID |
| `created_at` | `timestamp` | NOT NULL | 创建时间 |

**外键**：
- `role_id` → `roles(id)`
- `permission_id` → `permissions(id)`

### casbin_rule

Casbin v3 GORM Adapter 自动管理的策略规则表。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | `uint` | PK, AUTO_INCREMENT | 主键 |
| `ptype` | `varchar(100)` | | 规则类型：`p` (policy) 或 `g` (grouping) |
| `v0` | `varchar(100)` | | p: sub (角色), g: 子角色/用户 |
| `v1` | `varchar(100)` | | p: obj (资源), g: 父角色 |
| `v2` | `varchar(100)` | | p: act (操作) |
| `v3` | `varchar(100)` | | p: eft (效果: allow/deny) |
| `v4` | `varchar(100)` | | 预留 |
| `v5` | `varchar(100)` | | 预留 |

**示例数据**：

```sql
-- 策略规则 (p)
INSERT INTO casbin_rule (ptype, v0, v1, v2, v3) VALUES
('p', 'admin', '/dashboard', 'read', 'allow'),
('p', 'admin', '/admin/*', 'read', 'allow'),
('p', 'admin', '/admin/*', 'write', 'allow'),
('p', 'admin', 'user:create', 'write', 'allow'),
('p', 'user', '/dashboard', 'read', 'allow'),
('p', 'anonymous', '/login', 'read', 'allow');

-- 角色继承 (g)
INSERT INTO casbin_rule (ptype, v0, v1) VALUES
('g', 'alice', 'admin'),
('g', 'bob', 'user');
```

---

## 性能建议

### 索引策略

当前 GORM 自动迁移已创建的索引：

| 表 | 索引 | 类型 |
|----|------|------|
| `users` | `username` | UNIQUE |
| `users` | `email` | UNIQUE |
| `users` | `deleted_at` | 普通索引 |
| `roles` | `name` | UNIQUE |
| `roles` | `slug` | UNIQUE |
| `permissions` | `code` | UNIQUE |

### 建议补充索引（高频查询场景）

```sql
-- 用户角色查询
CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);

-- 角色权限查询
CREATE INDEX idx_role_permissions_role_id ON role_permissions(role_id);

-- Casbin 策略查询（按角色）
CREATE INDEX idx_casbin_rule_ptype_v0 ON casbin_rule(ptype, v0);

-- 用户登录时间排序
CREATE INDEX idx_users_last_login ON users(last_login_at DESC);
```

### 连接池配置

```yaml
database:
  max_open: 25    # 最大打开连接数
  max_idle: 10    # 最大空闲连接数
  max_lifetime: 300  # 连接最大存活时间（秒）
```

---

## 迁移指南

### 自动迁移

应用启动时自动执行：

```go
// backend/cmd/server/main.go
func autoMigrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &model.User{},
        &model.Role{},
        &model.Permission{},
    )
}
```

`AutoMigrate` **只会添加**列和索引，**不会删除**或修改已有列。如需破坏性变更，请手动执行 SQL 迁移。

### 手动迁移

```bash
# 连接到数据库
docker exec -it simv-postgres psql -U postgres -d simv

# 执行迁移 SQL
psql> ALTER TABLE users ADD COLUMN department_id INTEGER;
psql> CREATE INDEX idx_users_department ON users(department_id);
```

### 回滚

GORM AutoMigrate 不支持回滚。需要回滚时，手动执行：

```sql
ALTER TABLE users DROP COLUMN department_id;
```

### 种子数据

应用首次启动时通过 Casbin `initializer.go` 写入默认权限策略，如果 `casbin_rule` 表中不存在 `p` 类型规则则写入种子数据。如需重置：

```sql
DELETE FROM casbin_rule;
-- 重启应用后自动重新写入种子策略
```
