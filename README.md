# uiam-sdk-go

[UIAM](https://github.com/uiam-net) 的官方 Go 客户端 SDK。**仅依赖标准库**——`go get` 即用，零传递依赖。

同一套消费端 wire 契约与 `uiam-sdk-kotlin` / `uiam-sdk-typescript` 平级：DTO 逐字段镜像服务端
snake_case 契约，并由 wire fixtures 钉形测试防漂移（见下文「契约同步」）。

```bash
go get github.com/uiam-net/uiam-sdk-go
```

## 包结构

目录即服务端 API 能力面——每个域包对应 UIAM 的一组 API 与一类调用者：

| 包 | API 面 | 调用者 | 能力 |
|---|---|---|---|
| `rest/` | — | （基础层） | 统一请求管线 `Client.Do`、标准错误模型 `APIError`/`TransportError`、分页信封 `PageResult[T]`、列表标准参数 `PageQuery`、RSQL Filter DSL、`TokenStorage` |
| `authentication/` | `/v1` 认证 | 未登录用户 | 密码登录（MFA/租户/空间 pending 门）、刷新、登出、OIDC `client_credentials` 机器令牌、JWKS 本地 RS256 验签、验证码、扫码 / 魔法链接 / Passkey / 社交连接器、自助注册、找回密码、SPA 授权与同意、认证流程编排 |
| `account/` | `/v1/user` | 已登录用户 | 个人概览/资源/权限树、在线会话管理、资料与 MFA 因子（TOTP/SMS/备份码）、租户/空间上下文切换、可见应用与 SSO launch、应用分组、个人 API Key（铸造/内省/吊销）、登录历史 |
| `management/` | `/admv1` | 管理员 | 组织/用户（批导、重置密码、停启用）/空间/角色/权限目录同步、应用全生命周期与模板、多模型权限（ABAC/ACL/authz 决策）、成员风险画像与离职信号、AI 治理洞察（摘要/NL 查询/解释）、访问申请审批、身份源与桥接、webhook、RFC 7591 注册令牌 |
| `platform/` | `/sysv1` | 平台运维 | 系统初始化与状态、租户开通编排（provision / bind-admin） |
| `agent/` | Agent-first | AI Agent / 机器 | 统一策略决策（Envoy / MCP JSON-RPC）、Programmatic PDP、托管数字员工 broker、出站授权与 3LO、RAG 授权过滤、HITL 审批 + Mandate、Workload Identity 联邦、Ephemeral Sub-Agent 短令牌、UTIS 工具提供方 |

根包 `uiam` 是组合根：`Client` 内嵌 `*rest.Client`（令牌保管与请求管线直接可用），
五受众面客户端挂载其上；面内业务以子客户端分组（Authing 范式）——
`client.Authentication.Login(...)`、`client.Account.Profile.ChangePassword(...)`、
`client.Management.Users.BatchImport(...)`、`client.Agent.ToolProviders.Create(...)`。

## 快速上手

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

// 密码登录 + pending 门处理（MFA / 租户选择 / 空间选择）
resp, err := client.Authentication.Login(ctx, &authentication.LoginRequest{Identifier: "neo", Password: "pw"})
if err != nil { return err }
switch {
case resp.RequiresMfa:
    resp, err = client.Authentication.VerifyMFA(ctx, &authentication.MfaVerifyRequest{MfaToken: resp.MfaToken, Code: code})
case resp.RequiresTenantSelection:
    resp, err = client.Authentication.SelectTenant(ctx, &authentication.SelectTenantRequest{TenantCode: "acme", SelectionToken: resp.SelectionToken})
}
_ = resp // 令牌已自动写入 TokenStorage，后续请求自动附 Bearer

me, _ := client.Authentication.Me(ctx)

// RSQL Filter DSL + 标准列表查询（个人 API Key）
f := rest.Filter{}.Eq("name", "ci").In("status", "active")
keys, _ := client.Account.ApiKeys.List(ctx, account.ApiKeyListQuery{Filter: f.String(), Page: 1, Size: 20})

// 网关/资源服务器场景：本地 RS256 验签（不出网校验令牌）
verifier := authentication.NewJWTVerifier(authentication.JWKSURL("https://uiam.example.com", "app-1"), nil)
claims, _ := verifier.Verify(ctx, rawAccessToken)
tenantCode, _ := claims["tenant_code"].(string)
```

令牌纪律：登录/刷新/选租户/MFA、扫码轮询、上下文切换等签发路径成功且 `access_token`
非空时自动写入 `TokenStorage`（默认内存实现，可注入自有实现）；pending 门响应（无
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
