# 用 Nginx 保护静态站点

Nginx 继续提供 HTML、附件和静态资源。每次读取文件前，`auth_request` 向本机 Go 处理器检查会话。即使浏览器禁用 JavaScript，文件也受保护。一个实例绑定一个站点、一个 issuer 和一个机密客户端。所有能登录该客户端的用户都能读取整个站点，请在 UIAM 限制应用访问范围。

## 部署

1. 在 UIAM 注册 OIDC Web 应用，启用授权码、refresh_token、PKCE S256、openid、client_secret_basic 和令牌内省。注册回调 `https://reports.example.com/_uiam/callback` 和后通道登出地址 `https://reports.example.com/_uiam/backchannel-logout`。确保 UIAM 能通过 HTTPS 访问后者。请使用签发的 ID Token 中的 issuer，发现文档须提供授权、令牌、JWKS、内省和结束会话端点。
2. 在 SDK 根目录启动示例。通过密钥管理工具注入环境变量 `UIAM_CLIENT_SECRET`。已有 Go 服务也可直接把 `nginxauth.New(ctx, cfg)` 返回的处理器挂到 `/_uiam/`，保留路径前缀。

   ```sh
   export SITE_ORIGIN=https://reports.example.com
   export UIAM_ISSUER=https://iam.example.com
   export UIAM_CLIENT_ID=reports
   export UIAM_CACHE_TTL=30s
   export UIAM_ABSOLUTE_TTL=8h
   export UIAM_IDLE_TTL=30m
   go run ./examples/nginx
   ```

3. 确认 `nginx -V` 包含 `--with-http_auth_request_module`，替换 [site.conf](site.conf) 的域名、证书和目录，在 http 块引入，执行 `nginx -t` 后重载。示例假设后端与 Nginx 同机，监听 127.0.0.1:9181。关闭其他能直接读取同一目录的入口，避免额外 location 或 CDN 缓存绕过检查。对登录和后通道接口按部署流量限速。
4. 在无痕窗口直接访问一个 HTML 文件和附件，应先跳转至 UIAM，登录后回到原路径和查询串。再从 UIAM 登出，重新请求文件应要求登录。停止 Go 处理器时应收到 5xx。切勿记录 Cookie、回调查询串、登出跳转 URL 或令牌。

## 浏览器接口

- `GET /_uiam/login?return_to=%2Fprivate.html` 启动登录。通常由 Nginx 将未认证的文件请求转给处理器。登录交易绑定浏览器 Cookie、一次性 state、nonce 和 PKCE，5 分钟失效。同一浏览器重新发起登录会覆盖上次交易。
- `GET /_uiam/session` 返回 200 和 `{"sub":"…","name":"…"}`（name 可省），未登录返回 401，内省不可用返回 503。此接口不跳转。页面可在恢复可见时重新检查，失败时隐藏内容。已下载的文件无法远程收回。
- 同源表单提交 `POST /_uiam/logout`，必须携带匹配 SITE_ORIGIN 的 Origin。先删除本地会话，再以 303 导向 UIAM 结束会话端点，按 OIDC 携带 id_token_hint。无本地会话时返回 204。访问令牌、刷新令牌和客户端密钥始终留在服务端。示例的站点访问日志仅记录 IP、方法、路径和状态，关闭了 /_uiam/ 下的访问与错误日志。UIAM 和中间代理也须关闭含查询串、Referer、Location、Cookie 或请求体的日志，避免授权码或 ID Token 泄漏。

```html
<form method="post" action="/_uiam/logout"><button>退出登录</button></form>
```

## 时效与限制

浏览器只用随机的 Secure、HttpOnly、SameSite=Lax、__Host- Cookie 标识会话。默认绝对时长 8 小时，空闲时长 30 分钟，两者均可调短至最少 1 秒。仅 Nginx 内部检查通过时重置空闲时间。配置中的 X-UIAM-Activity 由 Nginx 覆盖，浏览器直接轮询会话不会延长空闲期限。

若 UIAM 签发刷新令牌，访问令牌过期后首次请求触发服务端续期，同一会话串行刷新，保存轮换后的刷新令牌并重新执行内省。刷新失败清除会话，未签发刷新令牌则访问令牌到期后重新授权。示例默认缓存内省成功结果 30 秒，设 `UIAM_CACHE_TTL=0` 每次都查，库的零值也对应每次查询。内省必须返回 active 为 true 且 client_id 匹配。过期后查询失败直接拒绝访问。

后通道 POST 表单字段 `logout_token` 使用 RS256 和发现的 JWKS 验签，校验 issuer、受众、sub、时间、jti、事件和 nonce 禁令。接受最近 5 分钟内签发的通知，按 ID Token 的 sub 清除本站该用户的全部会话，包括命中内省缓存的会话。重复通知幂等。仅支持携带 sub 的 UIAM 通知。

会话、登录交易和重放记录仅保存在单进程内存中，重启需重新登录。多实例部署需共享这些状态并保证原子消费与失效，单靠粘性会话无法覆盖后通道登出。
