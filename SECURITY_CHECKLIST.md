# Security Configuration Checklist — Gin + Templ + React/htmx

## 1. 身份认证与会话安全 (Authentication & Session)
- [ ] 双 Token 机制: Access Token 有效期 ≤ 15 分钟, Refresh Token ≤ 7 天
- [ ] Cookie 设置: HttpOnly=true, Secure=true, SameSite=Strict
- [ ] Refresh Token Rotation: 每次刷新时颁发新 Refresh Token, 旧 Token 立即失效
- [ ] 密码哈希: 使用 bcrypt (cost ≥ 12) 或 argon2id
- [ ] 登录失败限制: 同一 IP 5 次失败后锁定 15 分钟 (已实现 RateLimit 中间件)
- [ ] 会话注销: 后端清除 Cookie, 前端清除本地状态

## 2. CSRF 防护 (Cross-Site Request Forgery)
- [ ] Double Submit Cookie 模式生效: Cookie 中的 csrf_token 与请求头 X-CSRF-Token 一致性校验
- [ ] htmx 配置: 通过 htmx.config.headers 全局附加 X-CSRF-Token
- [ ] React/AJAX 请求: 所有非 GET 请求手动附加 X-CSRF-Token 头
- [ ] SameSite=Strict 已设置, 防止跨站请求携带 Cookie

## 3. XSS 防护 (Cross-Site Scripting)
- [ ] Templ 模板: 使用 `templ.EscapeString()` 对所有用户输入进行转义
- [ ] React: 默认 JSX 已转义, 富文本使用 DOMPurify 消毒后再 `dangerouslySetInnerHTML`
- [ ] CSP 策略已配置: script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'
- [ ] X-Content-Type-Options: nosniff 防止 MIME 类型混淆攻击

## 4. 数据加密 (Data Encryption)
- [ ] 敏感字段存储: 使用 AES-256-GCM 对称加密 (手机号、身份证号等)
- [ ] 加密密钥管理: 密钥通过环境变量注入, 不硬编码在代码中
- [ ] 传输层: 生产环境强制 HTTPS (TLS 1.3)
- [ ] 请求签名: 关键数据传输使用 HMAC-SHA256 签名防篡改

## 5. 权限控制 (Access Control)
- [ ] Casbin RBAC 模型已配置: 页面级、按钮级两层控制
- [ ] 数据级权限: Service 层 RowFilter 函数强制行级隔离
- [ ] 列级权限: FilterColumns 函数限制敏感字段可见性
- [ ] 默认拒绝原则: 未明确授权的资源默认不可访问
- [ ] 权限中间件顺序: AuthRequired → CSRFProtection → PagePermission

## 6. HTTP 安全响应头
- [ ] X-Content-Type-Options: nosniff
- [ ] X-Frame-Options: DENY (禁止 iframe 加载)
- [ ] X-XSS-Protection: 1; mode=block
- [ ] Referrer-Policy: strict-origin-when-cross-origin
- [ ] Permissions-Policy: 限制摄像头、麦克风等 API
- [ ] Content-Security-Policy: 严格的 CSP 策略

## 7. 速率限制与 DDoS 防护
- [ ] RateLimit 中间件: 每 IP 60 req/min + 10 burst
- [ ] 登录接口单独限流: 更严格的 10 req/min
- [ ] 生产环境应前置反向代理 (Nginx/Cloudflare)

## 8. 数据库安全
- [ ] DSN 连接串通过环境变量注入
- [ ] 数据库用户最小权限原则
- [ ] PostgreSQL RLS 可选项: 如需更强隔离, 启用 RLS 策略
- [ ] SQL 注入防护: GORM 参数化查询, 禁止 Raw SQL 拼接

## 9. 依赖安全
- [ ] 定期运行 `go audit` 扫描 Go 依赖漏洞
- [ ] 定期运行 `npm audit` 扫描前端依赖漏洞
- [ ] Docker 镜像使用 distroless/alpine 最小化攻击面

## 10. 日志审计
- [ ] 记录所有权限拒绝事件 (403)
- [ ] 记录所有认证失败事件 (401)
- [ ] 敏感操作日志 (创建/删除用户、修改权限)
- [ ] 日志不包含密码、Token 等敏感信息
