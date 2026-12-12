package management

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 用户批导 / 详情 / 生命周期（uiam-core TenantUserController）----

// BatchImportUsersRequest 是 POST /admv1/users/batch 的请求体（数组信封）。
type BatchImportUsersRequest struct {
	Users []BatchImportUserRequest `json:"users"`
}

// BatchImportUserRequest 是批导单条（external_id = 外部系统主键，幂等键）。
type BatchImportUserRequest struct {
	Username    string `json:"username"`
	ExternalID  string `json:"external_id"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	MemberType  string `json:"member_type,omitempty"` // STANDARD / EXTERNAL，缺省 STANDARD
	Password    string `json:"password,omitempty"`    // 初始密码（可选）
}

// BatchImportResultItem 是批导逐条结果。
// status = CREATED / EXISTED / FAILED；HTTP 200 + FAILED 不是异常，逐条判断。
type BatchImportResultItem struct {
	ExternalID   string `json:"external_id"`
	Username     string `json:"username"`
	Status       string `json:"status"`
	MembershipID string `json:"membership_id"` // membership uuid，供外部系统回写对照
	Message      string `json:"message"`
}

// UserBatchImportResponse 是批量导入结果（fixtures admin/UserBatchImportResp.json；
// 幂等键 external_id，重放返回 EXISTED）。
type UserBatchImportResponse struct {
	Total   int                     `json:"total"`
	Created int                     `json:"created"`
	Existed int                     `json:"existed"`
	Failed  int                     `json:"failed"`
	Items   []BatchImportResultItem `json:"items"`
}

// UpdateUserRequest 是 PUT /admv1/users/{id} 的请求体；空字段服务端跳过不更新
// （Kotlin 全 nullable → 指针；此处 string 以 omitempty 表达「不更新」）。
type UpdateUserRequest struct {
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	MemberType  string `json:"member_type,omitempty"`
	Status      *int   `json:"status,omitempty"` // 1 = 启用, 0 = 暂停
}

// RoleBrief 是用户详情中的角色简要（RoleBriefResp）。
type RoleBrief struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// UserDetailResponse 是用户详情（fixtures admin/UserDetailResp.json；
// by-external-id 反查[弃用]/更新后回读）。
type UserDetailResponse struct {
	ID          string       `json:"id"`
	TenantID    string       `json:"tenant_id"`
	SpaceID     string       `json:"space_id"`
	Username    string       `json:"username"`
	DisplayName string       `json:"display_name"`
	Email       string       `json:"email"`
	Phone       string       `json:"phone"`
	AvatarURL   string       `json:"avatar_url"`
	MemberType  string       `json:"member_type"`
	Status      *int         `json:"status"`
	IsPrimary   *bool        `json:"is_primary"`
	ExternalID  string       `json:"external_id"`
	SpaceName   string       `json:"space_name"`
	Roles       []*RoleBrief `json:"roles"`
	HasPassword bool         `json:"has_password"`
	CreatedAt   string       `json:"created_at"`
	UpdatedAt   string       `json:"updated_at"`
}

// AdminUserListItemResponse 镜像 admin/UserResp.json（含混合劳动力 member_type）。
type AdminUserListItemResponse struct {
	ID            string           `json:"id"`
	TenantID      string           `json:"tenant_id,omitempty"`
	Username      string           `json:"username"`
	Nickname      string           `json:"nickname,omitempty"`
	RealName      string           `json:"real_name,omitempty"`
	Mobile        string           `json:"mobile,omitempty"`
	Email         string           `json:"email,omitempty"`
	Avatar        string           `json:"avatar,omitempty"`
	Gender        int              `json:"gender,omitempty"`
	Status        int              `json:"status"`
	Locked        int              `json:"locked"`
	LastLoginTime string           `json:"last_login_time,omitempty"`
	LastLoginIP   string           `json:"last_login_ip,omitempty"`
	CreatedAt     string           `json:"created_at,omitempty"`
	MemberType    string           `json:"member_type,omitempty"`
	ExternalID    string           `json:"external_id,omitempty"`
	CustomFields  []map[string]any `json:"custom_fields,omitempty"`
}

// BatchImportUsers POST /admv1/users/batch（存量账号批量导入；CIAM 客户预配传
// member_type = "EXTERNAL"）。HTTP 200 但条目 status=FAILED 不是异常，逐条判断。
func (n *UsersClient) BatchImport(ctx context.Context, req *BatchImportUsersRequest) (*UserBatchImportResponse, error) {
	var resp UserBatchImportResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/users/batch", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Users GET /admv1/users（租户用户列表，标准分页 + RSQL filter；filter 支持
// external_id==<value> 反查——by-external-id 读碎片的规范替代，Kotlin SDK
// AdminService 弃用注解同口径）。
func (n *UsersClient) List(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[UserDetailResponse], error) {
	var resp rest.PageResult[UserDetailResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/users", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ResetPassword POST /admv1/users/{id}/reset-password（管理员重置密码；
// 请求体 new_password，服务端 TenantUserController.kt ResetPasswordReq 同名锁死）。
func (n *UsersClient) ResetPassword(ctx context.Context, id, newPassword string) error {
	body := map[string]string{"new_password": newPassword}
	path := "/admv1/users/" + url.PathEscape(id) + "/reset-password"
	return n.c.Do(ctx, http.MethodPost, path, nil, body, nil, true)
}

// UpdateUser PUT /admv1/users/{id}（路径 id 为 membership uuid；返回更新后详情）。
func (n *UsersClient) Update(ctx context.Context, id string, req *UpdateUserRequest) (*UserDetailResponse, error) {
	var resp UserDetailResponse
	path := "/admv1/users/" + url.PathEscape(id)
	if err := n.c.Do(ctx, http.MethodPut, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SuspendUser POST /admv1/users/{id}/suspend（暂停：无法登录，存量令牌即时
// 断流；发 MembershipUpdatedEvent → webhook user.disabled）。
// 守卫码 tenant:user:update。
func (n *UsersClient) Suspend(ctx context.Context, membershipUUID string) error {
	path := "/admv1/users/" + url.PathEscape(membershipUUID) + "/suspend"
	return n.c.Do(ctx, http.MethodPost, path, nil, nil, nil, true)
}

// ActivateUser POST /admv1/users/{id}/activate（恢复已暂停用户）。
// 守卫码 tenant:user:update。
func (n *UsersClient) Activate(ctx context.Context, membershipUUID string) error {
	path := "/admv1/users/" + url.PathEscape(membershipUUID) + "/activate"
	return n.c.Do(ctx, http.MethodPost, path, nil, nil, nil, true)
}

func (n *UsersClient) Get(ctx context.Context, membershipUUID string) (*UserDetailResponse, error) {
	var response UserDetailResponse
	path := "/admv1/users/" + url.PathEscape(membershipUUID)
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

func (n *UsersClient) Delete(ctx context.Context, membershipUUID string) error {
	return n.c.Do(ctx, http.MethodDelete, "/admv1/users/"+url.PathEscape(membershipUUID), nil, nil, nil, true)
}

// OneTimePasswordResponse 是 HR 一次性密码签发响应（明文仅本次可见；server OneTimePasswordResp）。
type OneTimePasswordResponse struct {
	Password  string `json:"password"`
	ExpiresAt string `json:"expires_at"`
}

// IssueOneTimePassword POST /admv1/users/{id}/one-time-passwords（HR 一次性密码：
// 明文 password 仅本次响应可见，24h 有效；守卫码 tenant:user:reset_password）。
func (n *UsersClient) IssueOneTimePassword(ctx context.Context, id string) (*OneTimePasswordResponse, error) {
	var response OneTimePasswordResponse
	path := "/admv1/users/" + url.PathEscape(id) + "/one-time-passwords"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}
