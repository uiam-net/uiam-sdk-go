# uiam-sdk-go

UIAM 的官方 Go 客户端 SDK,与 `uiam-sdk-kotlin` / `uiam-sdk-typescript` 平级:
同一套消费端 wire 契约(wire snake_case),同一套防漂移纪律(wire fixtures 形状
钉死测试)。**仅依赖标准库**——`go get` 即用,零传递依赖。

```
module code.zhenbei.tech/uiam/sdk-go
```

- 2026-10-30 别名路径迁移:`codeup.aliyun.com/61cbb…/uiam/uiam-sdk-go` →
  `code.zhenbei.tech/uiam/sdk-go`(对齐 unilibs 家族缩名惯例),并接入内部
  goproxy(nginx 静态树,端口 9060)成为一等公民模块——消费方**免 netrc、免
  目录 clone**。codeup 长路径时代的旧 tag(v0.1.0–v0.3.0)对别名路径无效,
  自 **v0.4.0** 起在别名路径上发布。
- 2026-12-11 v0.6.0 按服务端 API 能力面拆包:单包 `iam/` 拆为
  `authn/ portal/ admin/ system/ agent/` 五个域包(见下节);`Client` 门面
  的 namespace 挂载与全部方法签名不变,只有直接 import `…/sdk-go/iam` 的
  代码需要改导入路径(迁移表见「v0.6.0 迁移」节)。

## 消费接入(代理模式,推荐)

```bash
go env -w GOPROXY=http://127.0.0.1:9060,https://goproxy.cn,direct
go env -w GONOSUMDB=code.zhenbei.tech   # 只跳公共校验库
```

勿把 `code.zhenbei.tech` 塞 `GOPRIVATE`——那会让 go 绕过本代理直连 VCS。
随后直接:

```bash
go get code.zhenbei.tech/uiam/sdk-go@v0.6.0   # 或 @main 伪版本跟随远端 HEAD
```

legacy 直连模式(代理不可达时的兜底):模块走 go 网络发现 + netrc 三件套,
见 unilibs-go [INTEGRATION.md](../../unilibs/unilibs-go/unilibs-go/INTEGRATION.md)
§3.2(机器准备口径与 codeup 私有仓一致)。

## 目录结构（强制分层原则，v0.6.0 起）

目录即 API 能力面：**每个服务端 API 面一个域包**（`authn/ portal/ admin/
system/ agent/`），RESTful 标准基础类进 `rest/`；根包是组合根（Client 装配
各域 namespace，内嵌 `*rest.Client`）。域包内部再按资源主题拆文件（如
`admin/organizations.go`、`agent/broker.go`），不再有千行大文件。后续新增
能力按同一原则归目录——新 API 面另立域包，RESTful 标准进 `rest/`。

```
uiam-sdk-go/
├── client.go            # 组合根：Config + Client（内嵌 *rest.Client，挂载全部域 namespace）
├── rest/                # RESTful 标准基础类（零 IAM 语义，仅依赖标准库）
│   ├── client.go        #   统一请求管线 Client.Do（Bearer/默认头/解码/错误解析）
│   ├── errors.go        #   标准错误模型 APIError / TransportError
│   ├── page.go          #   分页信封 PageResult[T] / Pagination（wire 形状 {data,pagination}）
│   ├── pagequery.go     #   列表查询标准参数 PageQuery（page/size/sort/q/filter）
│   ├── filter.go        #   Filter DSL：RSQL AND-only 子集构建器（Eq/Ne/Gt/Ge/Lt/Le/In）
│   └── token.go         #   TokenStorage 接口 + 内存实现
├── authn/               # /v1 认证域：登录/MFA/选租户/刷新/登出、OIDC client_credentials
│   │                    #   机器令牌、JWKS 本地验签、验证码、扫码/魔法链接/Passkey/
│   │                    #   连接器、公共注册、密码重置、授权与同意、认证流程编排
├── portal/              # /v1/user 用户门户：概览、会话、资料与 MFA、上下文切换、
│   │                    #   应用门户、应用分组、个人 API Key、登录历史
├── admin/               # /admv1 管理面：组织/用户/空间/角色/权限、应用与模板、
│   │                    #   多模型权限(ABAC/ACL)、风险画像、AI 治理洞察、访问申请、
│   │                    #   身份源与桥接、webhook、RFC 7591 注册令牌
├── system/              # /sysv1 平台面：系统初始化/状态、租户开通 provision
├── agent/               # Agent-first 面：统一决策、broker 数字员工、出站授权、
│   │                    #   RAG 过滤、HITL 审批、Workload Identity、Sub-Agent
│   │                    #   短令牌、UTIS 工具提供方（挂 AgentNamespace，与
│   │                    #   Kotlin/TS SDK 一致）
├── internal/wiretest/   # fixtures 钉形测试共享助手（仅仓内 _test 可用）
├── testdata/wire/       # wire 契约 fixtures（唯一事实源在 uiam-server，拷贝挂靠）
└── scripts/             # 发布管线（对齐 unilibs-go 家族工具链口径）
    ├── task.ts          #   任务总入口：gate/tag/deploy/ship/build/verify/probe
    └── mpub.ts          #   打包器：x/mod/zip 同源规则的 TS 移植（家族共用蓝本）
```

## v0.6.0 迁移（iam 单包 → 五域包）

`Client` 的 namespace 字段与方法签名完全不变；只有 import 路径与类型限定符
要改。`iam.` 前缀按下表替换：

| 旧（≤v0.5.0） | 新（v0.6.0） | 装载内容 |
|---|---|---|
| `iam.LoginRequest` 等 | `authn.` | 登录/MFA/注册/密码重置/验证码/扫码/魔法链接/Passkey/连接器/授权/流程/OIDC 机器令牌/`JWTVerifier` |
| `iam.UserOverviewResponse` 等 | `portal.` | 概览/会话/资料 MFA/上下文切换（`SwitchContextRequest`）/应用/分组/个人 API Key |
| `iam.AdminApplicationCreateRequest` 等 | `admin.` | /admv1 全量（组织/用户/空间/角色/权限/应用/模板/ABAC/ACL/风险/洞察/访问申请/身份源/桥接/webhook/注册令牌） |
| `iam.SystemInitRequest`、`iam.TenantProvisionRequest` | `system.` | 初始化/状态/provision/bind-admin |
| `iam.ProgrammaticDecisionRequest` 等 | `agent.` | 决策/broker/出站/RAG/审批/workload/UTIS 工具提供方 |

注意两个跨域复用点：`portal.UserSpacesResponse` 引用 `admin.SpaceResponse`
（同一服务端 SpaceResp wire 形状，单一声明）；UTIS 工具提供方端点在 /admv1
但挂在 `AgentNamespace` 下（与 Kotlin/TS SDK 的服务拆分一致）。
已知的仓外消费方 `uiam-sidecar`（钉 v0.5.0）升级时改两处：
`iam.NewJWTVerifier/JWTVerifier` → `authn.`；`iam.BridgeNamespace/Bridge*` → `admin.`。

## 能力面(v0.6.0)

| namespace | 端点 | 说明 |
|---|---|---|
| `Auth` | `POST /v1/login` | 密码登录;响应携带 MFA / 租户选择 / 空间选择 pending 门 |
| | `POST /v1/auth/mfa/verify` | MFA 二段验证(服务端已标 deprecated,行为保留至 v3.0) |
| | `POST /v1/login/select-tenant` | 登录期租户/空间选择(selection_token 免密 / 密码重登双路径) |
| | `GET /v1/auth/available-tenants?identifier=` | 跨租户账号候选租户 |
| | `GET /v1/auth/login-options[?client_id=]` | 登录方式协商(连接器/passkey/扫码/自助注册) |
| | `POST /v1/refresh` | 无感续期(缺省用 TokenStorage 存量 refresh_token) |
| | `GET /v1/auth/me` | 当前登录用户 |
| | `POST /v1/token/switch-tenant` | 切换租户重签令牌 |
| | `POST /v1/logout` / `POST /v1/logout/all` | 登出(成功后清空本地令牌) |
| | `POST /v1/authn/bridge/consume` | 社交登录回跳桥接令牌换令牌 |
| `Overview` | `GET /v1/user/overview` `/resources` `/permissions` | 权限/菜单/概览(permissions 为**裸数组**,非分页信封) |
| `Sessions` | `GET /v1/user/sessions?current=&size=` / `DELETE /v1/user/sessions[/{sessionId}]` | 在线会话(分页信封 PageResult;吊销单个/全部) |
| `Register` | `POST /v1/register` | 自助注册 |
| `PasswordReset` | `POST /v1/user/password/reset/{request,confirm}` | 找回密码 |
| `Flow` | `POST /v1/authn/flow-instances` / `GET …/{flowToken}` / `POST …/{flowToken}/stages/{bindingUuid}` | 认证流程编排;匿名路由(flow_token 即凭证),令牌在 COMPLETED result 一次性下发,本 namespace 不隐式写 TokenStorage |
| `Authorize` | `POST /v1/auth/authorize` / `GET …/params` / `POST /v1/auth/consent` | SPA 授权(access_token 换授权码)+ 参数校验/consent 信息 + 同意/拒绝 |
| `Captcha` | `POST /v1/captcha` `…/refresh` `…/verify` | 图形验证码生成/刷新/校验(匿名可调) |
| `QrLogin` | `POST /v1/authn/qr/sessions` / `GET|POST …/{qrToken}…` | 扫码登录:创建取码、轮询(CONFIRMED 自动落 TokenStorage)、确认/拒绝 |
| `MagicLink` | `POST /v1/magic-link/{request,verify}` | 邮箱魔法链接免密登录 |
| `Passkey` | `POST /v1/authn/passkey/{attestation,assertion}/{options,result}` / `GET|DELETE|PUT …/credentials` | WebAuthn 注册/认证挑战 + 凭证列表/删除/改名 |
| `Connectors` | `GET /v1/connectors` / `GET …/identities` | 空间连接器目录与当前用户社交身份列表 |
| `Profile` | `GET|PUT /v1/user/profile` / `PUT …/password` / `…/mfa/**` | 个人资料、改密与 MFA 因子管理(TOTP/SMS/备份码,12 端点) |
| `Security` | `GET /v1/user/security/login-history` | 登录历史(分页,limit 缺省回落 20) |
| `Applications` | `GET /v1/user/applications` / `POST …/{id}/launch` | 用户可见应用列表与 SSO 启动 |
| `AppGroups` | `GET /v1/user/app-groups` | 应用分组 |
| `ApiKeys` | `POST|GET /v1/user/apikeys` | API Key 创建(一次性明文回显)与 RSQL 过滤分页 |
| `Context` | `GET /v1/user/{tenants,spaces,context}` / `GET /v1/user/tenants/{tenantId}/spaces` / `POST /v1/user/context` | 租户/空间上下文查询与切换(切换签发的新令牌落存储) |
| `Discovery` | `POST /api/public/tenant-discovery` | 标识符发现租户(匿名;服务端仅 POST) |
| `Admin` | `/admv1/**`(60+ 端点) | 空间管理面:组织/用户(批导/重置密码/停启用)/空间(建空间/组织树)/角色(建角色/绑权限/绑用户/role-mining)/权限(目录批登记/描述 AI/推荐/使用分析)、应用全生命周期(create/suspend/activate/角色全量替换/密钥重置/活跃令牌清单与吊销)与模板目录、webhook 生命周期(建/开关/投递清单/删)、RFC 7591 注册令牌签发/列表/吊销、访问申请审批、ABAC/ACL/authz 决策与模型绑定、风险画像与离职信号、安全/审计/身份 NL 查询与摘要;鉴权 = per-tenant 机器 token 或管理会话,空间经 `X-Space-Id` 头 |
| `IdentitySource` | `/admv1/identity-sources/**` | 身份源登记/密钥轮换/主权过渡与同步任务(claim/ack 走 Bridge DTO) |
| `Bridge` | `/admv1/identity-sources/{uuid}/bridge/**` | 身份桥接:manifest 拉取/同步批次/主体解析/回执确认/同步任务编排 |
| `System` | `GET /sysv1/system/status` / `POST /sysv1/system/init` | 平台初始化与状态(未初始化系统唯一免鉴权写入口) |
| `Provision` | `POST /sysv1/tenants/provision` / `POST /sysv1/tenants/{uuid}/admin` | 企业开通编排与租户管理员初始化(tenant_provisioner 机器 token 或 system_admin 会话) |
| `OIDC` | `POST /oauth2/token`(client_credentials) | SERVICE 应用机器令牌换发(Agent 凭证模式的底层通道) |
| `Agent` | `/v1/decisions`、`/v1/authz/**`、`/v1/broker/**`、`/v1/user/{outbound-*,agent-approvals}`、`/v1/agents/**`、`/oauth2/workload-token`、`/admv1/tool-providers/**` | Agent-first 能力域:统一策略决策(Envoy/MCP)、Programmatic PDP、托管数字员工 broker、出站授权与 3LO、RAG 过滤、HITL 审批+Mandate、Workload 联邦换票、Ephemeral Sub-Agent、UTIS 工具提供方登记/轮换/清单同步 |
| `JWTVerifier` | `GET /oauth2/jwks.json?appId=` | **本地 RS256 验签**:kid 缓存、未知 kid 重拉、同 kid 轮换强制重拉兜底、exp 带 60s 偏差——服务端消费方不出网每请求校验令牌 |

令牌管理:登录/刷新/选租户/MFA、qr-login 轮询、context 切换等签发路径成功且
`access_token` 非空时自动写入 `TokenStorage`(内存实现为默认,可注入自有实现);
此后所有需认证请求自动附 `Authorization: Bearer`。pending 门响应
(access_token 为空)不落存储;`Flow` 全程不隐式落存储(令牌在 result 一次性下发)。

错误模型:非 2xx → `*rest.APIError`(HTTPStatus 权威;problem+json 单一错误契约,
`Code` 为 snake_case 字符串业务码、`Msg` 取 `detail`,R6 起 uiam-server 不再返回
旧 `{code:int,msg}` 信封,解析亦不识别);网络/解码失败 → `*rest.TransportError`。
分页信封 `rest.PageResult[T]`、列表标准参数 `rest.PageQuery`、Filter DSL
`rest.Filter` 都在基础包;原始调用兜底走 `client.Do`(内嵌自 `rest.Client`)。

## 快速上手

```go
import (
    uiam "code.zhenbei.tech/uiam/sdk-go"
    "code.zhenbei.tech/uiam/sdk-go/authn"
    "code.zhenbei.tech/uiam/sdk-go/portal"
    "code.zhenbei.tech/uiam/sdk-go/rest"
)

client, _ := uiam.New(uiam.Config{
    BaseURL:       "https://uiam.example.com",
    DefaultHeader: map[string]string{"X-Tenant-Code": "acme"},
})

// 密码登录 + pending 门处理
resp, err := client.Auth.Login(ctx, &authn.LoginRequest{Identifier: "neo", Password: "pw"})
if err != nil { return err }
switch {
case resp.RequiresMfa:
    resp, err = client.Auth.VerifyMFA(ctx, &authn.MfaVerifyRequest{MfaToken: resp.MfaToken, Code: code})
case resp.RequiresTenantSelection:
    resp, err = client.Auth.SelectTenant(ctx, &authn.SelectTenantRequest{TenantCode: "acme", SelectionToken: resp.SelectionToken})
}
_ = resp // 令牌已自动入存储,后续请求自动带 Bearer

me, _ := client.Auth.Me(ctx)

// RSQL Filter DSL（rest 基础类）+ 标准列表查询
f := rest.Filter{}.Eq("name", "prod").In("status", "active", "open")
keys, _ := client.ApiKeys.List(ctx, portal.ApiKeyListQuery{Filter: f.String(), Page: 1, Size: 20})

// 服务端本地验签(网关/资源服务器场景)
verifier := authn.NewJWTVerifier(authn.JWKSURL("https://uiam.example.com", "app-1"), nil)
claims, _ := verifier.Verify(ctx, rawAccessToken)
tenantCode, _ := claims["tenant_code"].(string)
```

## 契约同步(防漂移纪律)

fixtures 唯一事实源在 `uiam-server/uiam-server/src/test/resources/contract/wire/`,
由服务端 `ConsumerWireSnapshotTest` 维护。SDK 通过 `testdata/wire/` 拷贝挂靠:
各域包的 `fixtures_wire_test.go`（共享助手在 `internal/wiretest`）把每个 DTO
钉死在 fixture 形状上,服务端契约一漂移,Go 侧测试即红。
**服务端改消费端 Resp 契约后**(对齐仓 AGENTS.md 的五步清单):

```bash
cd uiam-sdk-go
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/auth/*.json testdata/wire/auth/
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/userportal/*.json testdata/wire/userportal/
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/session/*.json testdata/wire/session/
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/authn-flow/*.json testdata/wire/authn-flow/
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/admin/*.json testdata/wire/admin/
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/agent/*.json testdata/wire/agent/
cp ../uiam-server/uiam-server/src/test/resources/contract/wire/apikey/*.json testdata/wire/apikey/
go test ./...   # 必须绿;红 = SDK DTO 需要同步改
```

## 路线图(对齐 Kotlin/TS SDK 的其余 namespace)

oidc/pkce、注册邀请(`/v1/invite/{code}`),以及本轮有意留白的子集面:
connectors 的社交登录发起/绑定(auth-url/callback/login/bind/unbind)、
userportal applications 详情、api-keys 删除、discovery 的空间详情、
admin 应用 create/update 与弃用端点(Kotlin SDK 无对应镜像或
服务端已 @Deprecated,宁缺勿编造)。按消费方需求逐个补,每个 namespace 落地时
同步挂 fixtures 测试。

## 与业务侧 IAM kit 的关系

本 SDK 是 UIAM 的**薄客户端**(只做消费端契约镜像);业务系统里的
"local/uiam 双模式 IAM 抽象层"(如 unilearning 的 unile-go/iam)是另一层——
它们的 uiam 端可以基于本 SDK 重构,把"自写客户端"换成官方 SDK,消契约漂移。
现成适配件:`unilibs-go/unilibs-iam`(module `code.zhenbei.tech/unilibs/iam-uiam`,
`uiam.NewService` 直出 `api.Service`)。

## 构建与发布(goproxy 管线)

发布目标 = 内部 goproxy(nginx 静态文件树,拉取式协议
`/<模块>/@v/{list,*.info,*.mod,*.zip}`;发布 = PUT 四件套,Basic auth)。
工具链对齐 unilibs-go 家族(TS 零依赖,node ≥22.18 原生执行):

```bash
npm run probe              # 体检:node/go/令牌/代理可达/tag 现状
npm run gate               # 门禁:GOWORK=off 构建 + 全量测试
npm run verify -- v0.6.0   # 终极演练:本地代理树 + 真实 go 客户端拉取(不触生产)
npm run ship -- v0.6.0     # 发版一条龙:门禁 → 补 tag → 推送 → PUT 上传
curl -s http://127.0.0.1:9060/code.zhenbei.tech/uiam/sdk-go/@v/list   # 代理侧抽查
```

- 发布令牌唯一事实源 `scripts/goproxy.env`(gitignored,模板
  `goproxy.env.example`);跨机发布 `PROXY_TO=http://<ac23内网IP>:9060`。
- **tag 永不挪动、已发布版本永不重发**:代理是静态树,消费方 go.sum 钉死
  zip hash(mpub 打包流可复现但非逐字节冻结,重发即 hash 冲突)。
- 单 module 居仓根,tag 无目录前缀(`vX.Y.Z`,同 unilibs-iam);别名路径
  有效版本自 v0.4.0 起(v0.1.0–v0.3.0 打在 codeup 长路径时代的 commit 上)。
