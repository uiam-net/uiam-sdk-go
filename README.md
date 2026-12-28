# uiam-sdk-go

[UIAM](https://github.com/uiam-net) 的官方 Go 客户端 SDK。**仅依赖标准库**——`go get` 即用，零传递依赖。

同一套消费端 wire 契约与 `uiam-sdk-kotlin` / `uiam-sdk-typescript` 平级：DTO 逐字段镜像服务端
snake_case 契约，并由 wire fixtures 钉形测试防漂移（见下文「契约同步」）。

```bash
go get github.com/uiam-net/uiam-sdk-go
```

使用 Nginx 托管敏感 HTML 或附件时，参见 [auth_request 接入示例](examples/nginx/README.md)。

## 包结构

目录即服务端 API 能力面——每个域包对应 UIAM 的一组 API 与一类调用者：

| 包 | API 面 | 调用者 | 能力 |
|---|---|---|---|
| `rest/` | — | （基础层） | 统一请求管线 `Client.Do`、标准错误模型 `APIError`/`TransportError`、分页信封 `PageResult[T]`、列表标准参数 `PageQuery`、RSQL Filter DSL、`TokenStorage` |
| `authentication/` | `/v1` 认证 | 未登录用户 | 认证流程编排（Flow：密码/MFA/租户选择等阶段）、刷新、登出、OIDC 发现与 S256 URL 构造、公开/机密客户端授权码换发、机器令牌、刷新/内省/吊销、userinfo 和 JWKS、本地 RS256 验签、验证码、扫码 / 魔法链接 / Passkey / 社交连接器、自助注册、公开空间、找回密码、SPA 授权与同意 |
| `account/` | `/v1/user` | 已登录用户 | 个人概览/资源/权限树、在线会话管理、资料与 MFA 因子（TOTP/SMS/备份码）、租户/空间上下文切换、可见应用与 SSO launch、应用分组、个人 API Key（铸造/内省/吊销）、登录历史 |
| `management/` | `/admv1` | 管理员 | 组织/用户（批导、重置密码、停启用）/空间/角色/权限目录同步、应用全生命周期与模板、多模型权限（ABAC/ACL/authz 决策）、成员风险画像与离职信号、AI 治理洞察（摘要/NL 查询/解释）、访问申请审批、身份源与桥接、webhook、RFC 7591 注册令牌 |
| `platform/` | `/sysv1` | 平台运维 | 系统初始化与状态、租户开通编排（provision / bind-admin）、企业安装与操作者范围绑定（installations） |
| `agent/` | Agent-first | AI Agent / 机器 | 统一策略决策（Envoy / MCP JSON-RPC）、Programmatic PDP、托管数字员工 broker、出站授权与 3LO、RAG 授权过滤、HITL 审批 + Mandate、Workload Identity 联邦、Ephemeral Sub-Agent 短令牌、UTIS 工具提供方 |

根包 `uiam` 提供三个构造入口，按调用者身份选择——SDK 类型即能力发现，授权由服务端执行：

| 入口 | 用途 | 公开形态 |
|---|---|---|
| `NewUserClient` | 当前账号自助 | `Authentication` 认证门面（白名单方法，机器令牌与指定目标登出不在此入口）+ 九个自助子客户端：`user.Sessions.List(...)`、`user.Profile.ChangePassword(...)` |
| `NewAdminClient` | 租户管理 / 平台运维 / 获授权程序 | 两个管理域调用点显式区分：`admin.Tenant.Users.BatchImport(...)`（/admv1）、`admin.Platform.Provision.CreateTenant(...)`（/sysv1）；`Authentication` 为完整认证面（含 `OIDC.ClientCredentials` 机器令牌） |
| `New` | 完整组合根 | 五受众面全量挂载（含 `Agent` 机器面），`*rest.Client` 内嵌、原始调用兜底；Agent 运行调用沿用 `client.Agent.*` 或 `agent.NewAgentClient(rest.New(cfg))` |

三个入口的请求管线与默认令牌存储**按实例隔离**（不同用户/租户/平台身份用不同实例）；
`Config.DefaultHeader` 在 `NewUserClient` / `NewAdminClient` 构造时**复制固定**（构造后
修改原 map 不影响实例），原组合根 `New` 沿用调用方传入的 map（既有共享语义不变）。
令牌经 `Tokens()` 读写，管理员会话登录自动写入，机器令牌由调用方显式装入对应实例。

## 快速上手

OAuth 密码授权已停用。`OIDC.Token` 对 `GrantType: "password"` 直接返回错误，不发送网络请求。请改用托管登录和带 PKCE（S256）的授权码流程。原有 UIAM 账户密码登录不受影响。

```go
import (
    uiam "github.com/uiam-net/uiam-sdk-go"
    "github.com/uiam-net/uiam-sdk-go/authentication"
    "github.com/uiam-net/uiam-sdk-go/account"
    "github.com/uiam-net/uiam-sdk-go/rest"
)

client, _ := uiam.New(uiam.Config{
    BaseURL:       "https://uiam.example.com",
    DefaultHeader: map[string]string{"X-Tenant-Code": "acme"},
})

// 通过认证流程（Flow）完成登录（密码 / MFA / 租户选择按阶段推进）
inst, err := client.Authentication.Flow.Start(ctx, &authentication.FlowInstanceCreateRequest{TenantCode: "acme"})
if err != nil { return err }
for inst.State == "PENDING" && inst.CurrentStage != nil {
    var req authentication.StageExecuteRequest
    switch inst.CurrentStage.StageType {
    case "PASSWORD":
        req = authentication.StageExecuteRequest{Identifier: "neo", Password: "pw"}
    case "MFA_VALIDATE":
        req = authentication.StageExecuteRequest{Code: code}
    case "TENANT_SELECTION":
        req = authentication.StageExecuteRequest{TenantCode: "acme"}
    }
    inst, err = client.Authentication.Flow.ExecuteStage(ctx, inst.FlowToken, inst.CurrentStage.BindingUUID, &req)
    if err != nil { return err }
}
_ = inst // Flow COMPLETED 时令牌已自动写入 TokenStorage，后续请求自动附 Bearer

me, _ := client.Authentication.Me(ctx)

// RSQL Filter DSL + 标准列表查询（个人 API Key）
f := rest.Filter{}.Eq("name", "ci").In("status", "active")
keys, _ := client.Account.ApiKeys.List(ctx, account.ApiKeyListQuery{Filter: f.String(), Page: 1, Size: 20})

// 网关/资源服务器场景：本地 RS256 验签（不出网校验令牌）
verifier := authentication.NewJWTVerifier(authentication.JWKSURL("https://uiam.example.com", "app-1"), nil)
claims, _ := verifier.Verify(ctx, rawAccessToken)
tenantCode, _ := claims["tenant_code"].(string)
```

**双入口（按身份裁剪能力面）**：

```go
import (
    uiam "github.com/uiam-net/uiam-sdk-go"
    "github.com/uiam-net/uiam-sdk-go/authentication"
    "github.com/uiam-net/uiam-sdk-go/management"
    "github.com/uiam-net/uiam-sdk-go/platform"
)

// 用户自助：认证门面白名单 + 自助子客户端
user, _ := uiam.NewUserClient(uiam.Config{BaseURL: "https://uiam.example.com"})
inst, _ := user.Authentication.Flow.Start(ctx, nil)
_, _ = user.Authentication.Flow.ExecuteStage(ctx, inst.FlowToken, inst.CurrentStage.BindingUUID, &authentication.StageExecuteRequest{Identifier: "neo", Password: "pw"})
sessions, _ := user.Sessions.List(ctx, 1, 20) // 自动附 Bearer
me, _ := user.Authentication.Me(ctx)

// 管理：租户域与平台域用**各自实例**——不同身份不同实例，租户头/令牌互不串用
tenantAdmin, _ := uiam.NewAdminClient(uiam.Config{
    BaseURL:       "https://uiam.example.com",
    DefaultHeader: map[string]string{"X-Tenant-Id": "t-acme"},
})
tenantAdmin.Tokens().Set("<tenant-admin-token>", "") // 管理员会话令牌（或登录签发自动写入）
_, _ = tenantAdmin.Tenant.Users.BatchImport(ctx, &management.BatchImportUsersRequest{
    Users: []management.BatchImportUserRequest{{Username: "erin", ExternalID: "ext-1"}},
})

// 平台域独立实例：机器令牌（OIDC 换取直返、不自动落存储，调用方显式装入）
platformAdmin, _ := uiam.NewAdminClient(uiam.Config{BaseURL: "https://uiam.example.com"})
machine, _ := platformAdmin.Authentication.OIDC.ClientCredentials(ctx, &authentication.ClientCredentialsRequest{
    ClientID: "svc-app", ClientSecret: "svc-sec",
})
platformAdmin.Tokens().Set(machine.AccessToken, "")
_, _ = platformAdmin.Platform.Provision.CreateTenant(ctx, &platform.TenantProvisionRequest{Code: "acme-prod", Name: "Acme"})
_ = sessions
_ = me
```

令牌纪律：Flow 完成（`COMPLETED`）、刷新、扫码轮询、上下文切换等签发路径成功且 `access_token`
非空时自动写入 `TokenStorage`（默认内存实现，可注入自有实现）；未完成阶段响应（无
`access_token`）不落存储。

错误模型：非 2xx → `*rest.APIError`（problem+json 单一错误契约，`Code` 为 snake_case
业务码、`Msg` 取 `detail`）；网络/解码失败 → `*rest.TransportError`。

## 契约同步（防漂移纪律）

各域包的 DTO 由 `testdata/wire/` 下的 wire fixtures 钉死形状（`*_test.go` 中的
fixtures 钉形测试，共享助手在 `internal/wiretest`）：fixture → 解码 → 再序列化的键
集合必须与 fixture 完全一致，多一个键（Go 结构超前于 wire）或少一个键（漏镜像）都
会测试失败。fixtures 唯一事实源在 UIAM 服务端 `contract/wire/` 快照目录。

## License

[Apache-2.0](LICENSE)
