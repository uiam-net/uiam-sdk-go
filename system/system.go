package system

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"errors"
	"fmt"
	"net/http"
)

// ---- 系统引导 DTO（服务端 SystemInitController /sysv1/system/**，公开端点：
// 空库首次引导用，无需认证）----

// SystemInitRequest 是 POST /sysv1/system/init 的请求体（服务端 SystemInitReq；
// 密码 8-100，用户名 3-50 字母数字下划线连字符，服务端校验不过 → 400）。
type SystemInitRequest struct {
	// AdminUsername 超级管理员用户名。
	AdminUsername string `json:"admin_username"`
	// AdminPassword 超级管理员初始密码（仅 init 响应链路使用，SDK 不落任何存储）。
	AdminPassword string `json:"admin_password"`
	// AdminEmail 管理员邮箱。
	AdminEmail string `json:"admin_email"`
	// AdminName 展示名，可选。
	AdminName string `json:"admin_name,omitempty"`
	// Force 开发环境重置并重新初始化（生产恒拒绝）。
	Force bool `json:"force"`
}

// SystemInitResponse 是 POST /sysv1/system/init 的响应（服务端 SystemInitResp）。
type SystemInitResponse struct {
	SystemTenantID       string         `json:"system_tenant_id"`
	AdminUserID          string         `json:"admin_user_id"`
	SystemAdminRoleID    string         `json:"system_admin_role_id"`
	InitialConfig        map[string]any `json:"initial_config"`
	InitializedAt        string         `json:"initialized_at"`
	DefaultSpaceID       string         `json:"default_space_id"`
	DefaultApplicationID string         `json:"default_application_id"`
}

// SystemStatusResponse 是 GET /sysv1/system/status 的响应（服务端
// SystemInitStatusResp；未初始化时仅 initialized=false 有意义）。
type SystemStatusResponse struct {
	Initialized     bool   `json:"initialized"`
	InitializedAt   string `json:"initialized_at"`
	SystemTenantID  string `json:"system_tenant_id"`
	SuperAdminID    string `json:"super_admin_user_id"`
	Version         string `json:"version"`
	CanReinitialize bool   `json:"can_reinitialize"`
}

// ErrSystemAlreadyInitialized 是 init 命中已初始化系统的 409 语义
// （幂等重试方据此把 409 视为已达终态，而非故障）。
var ErrSystemAlreadyInitialized = errors.New("uiam: system already initialized")

// SystemNamespace 系统引导（服务端 SystemInitController /sysv1/system/**，
// 公开端点：空库 bootstrap 的 status 探测与首次 init）。
type SystemNamespace struct {
	c *rest.Client
}

// NewSystemNamespace 构造系统引导域（组合根接入 Client 时调用）。
func NewSystemNamespace(c *rest.Client) *SystemNamespace { return &SystemNamespace{c: c} }

// Status GET /sysv1/system/status（空库探测：initialized=false → 可 init）。
func (n *SystemNamespace) Status(ctx context.Context) (*SystemStatusResponse, error) {
	var resp SystemStatusResponse
	if err := n.c.Do(ctx, http.MethodGet, "/sysv1/system/status", nil, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Init POST /sysv1/system/init（首次引导：系统租户 + 超级管理员 + 默认配置）。
// 已初始化时服务端答 409，本方法将其归一为 ErrSystemAlreadyInitialized
// （errors.Is 可判），调用方据此实现幂等引导。
func (n *SystemNamespace) Init(ctx context.Context, req *SystemInitRequest) (*SystemInitResponse, error) {
	var resp SystemInitResponse
	if err := n.c.Do(ctx, http.MethodPost, "/sysv1/system/init", nil, req, &resp, false); err != nil {
		var apiErr *rest.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusConflict {
			// 双锚点包装：errors.Is → 语义判定（幂等引导），errors.As →
			// 原始 HTTP 细节（审计/诊断）。
			return nil, fmt.Errorf("%w: %w", ErrSystemAlreadyInitialized, apiErr)
		}
		return nil, err
	}
	return &resp, nil
}
