package portal

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ---- 用户门户应用 DTO（服务端 UserApplicationController，前缀 /v1/user/applications；
// UserApplicationResp 服务端显式 @JsonProperty 锁 camelCase wire（clientId/logoUri 等），
// snake→camel 映射对无下划线键恒等；ApplicationLaunchResp 为 SNAKE_CASE wire）----

// AppVisibility 是应用可见性说明。
type AppVisibility struct {
	Source    string `json:"source"`
	ExpiresAt string `json:"expiresAt"`
	Reason    string `json:"reason"`
}

// AppSsoInfo 是应用的 SSO 启动信息。
type AppSsoInfo struct {
	Launchable bool   `json:"launchable"`
	LaunchURL  string `json:"launchUrl"`
}

// UserApplicationResponse 是用户可见应用条目（fixtures UserApplicationResp.json；
// id 为雪花 id 字符串，detail/launch 路径参数服务端 Long.toLongOrNull() 解析）。
type UserApplicationResponse struct {
	ID       string `json:"id"`
	ClientID string `json:"clientId"`
	Name     string `json:"name"`
	LogoURI  string `json:"logoUri"`
	HomeURI  string `json:"homeUri"`
	Type     string `json:"type"`
	// Protocol 是应用认证协议：OIDC / SAML / HEADER / LINK / LDAP_SERVER。
	Protocol   string        `json:"protocol"`
	Status     int           `json:"status"`
	Visibility AppVisibility `json:"visibility"`
	Sso        AppSsoInfo    `json:"sso"`
}

// AppLaunchPostForm 是 POST 绑定的自动提交表单（P2 SAML 预留）。
type AppLaunchPostForm struct {
	ActionURL string            `json:"action_url"`
	Fields    map[string]string `json:"fields"`
}

// ApplicationLaunchResponse 是 POST /v1/user/applications/{id}/launch 的响应
// （fixtures ApplicationLaunchResp.json）。binding=REDIRECT 时 launchUrl 有值、
// post 为 nil；binding=POST 时相反。非可启动协议是服务端业务异常，不会静默空值。
type ApplicationLaunchResponse struct {
	// Binding 是启动绑定方式：REDIRECT=跳转 launchUrl；POST=自动提交表单。
	Binding   string             `json:"binding"`
	LaunchURL string             `json:"launch_url"`
	Post      *AppLaunchPostForm `json:"post"`
}

// ApplicationsNamespace 用户门户应用面板 + SSO 启动（服务端
// UserApplicationController，前缀 /v1/user/applications，需 JWT）。
type ApplicationsNamespace struct {
	c *rest.Client
}

// NewApplicationsNamespace 构造应用门户域（集成员接入 Client 时调用）。
func NewApplicationsNamespace(c *rest.Client) *ApplicationsNamespace {
	return &ApplicationsNamespace{c: c}
}

// ApplicationListQuery 是 GET /v1/user/applications 的查询参数。参数名按服务端
// UserApplicationQuery 绑定为 camelCase（groupId/pageNum/pageSize/limit）：
// limit 存在时进入「前 N 条单页」模式（Dashboard 常用应用），否则按 pageNum/pageSize 分页。
type ApplicationListQuery struct {
	// GroupID 按应用分组 uuid 过滤。
	GroupID string
	// Keyword 按应用名称模糊匹配。
	Keyword string
	// PageNum 是页码（默认 1）。
	PageNum int64
	// PageSize 是每页大小（默认 20）。
	PageSize int64
	// Limit 非 0 时返回前 Limit 条，不分页。
	Limit int64
}

// List GET /v1/user/applications（当前用户可见应用，分页信封；服务端内存分页）。
func (n *ApplicationsNamespace) List(ctx context.Context, q ApplicationListQuery) (*rest.PageResult[UserApplicationResponse], error) {
	if q.PageNum < 1 {
		q.PageNum = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	query := url.Values{
		"pageNum":  []string{strconv.FormatInt(q.PageNum, 10)},
		"pageSize": []string{strconv.FormatInt(q.PageSize, 10)},
	}
	if q.GroupID != "" {
		query.Set("groupId", q.GroupID)
	}
	if q.Keyword != "" {
		query.Set("keyword", q.Keyword)
	}
	if q.Limit > 0 {
		query.Set("limit", strconv.FormatInt(q.Limit, 10))
	}
	var resp rest.PageResult[UserApplicationResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/applications", query, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Launch POST /v1/user/applications/{id}/launch（SSO 启动有副作用，R3 §1.2：
// GET 形态已弃用为兼容别名；SDK 只暴露 POST 形态）。
func (n *ApplicationsNamespace) Launch(ctx context.Context, id string) (*ApplicationLaunchResponse, error) {
	var resp ApplicationLaunchResponse
	path := "/v1/user/applications/" + url.PathEscape(id) + "/launch"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
