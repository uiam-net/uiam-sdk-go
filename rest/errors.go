package rest

import (
	"encoding/json"
	"fmt"
)

// APIError 是服务端返回非 2xx 时的错误。HTTPStatus 来自响应行，是权威值；
// Code 为 problem+json 的 snake_case 字符串业务码（R6 单一错误契约，uiam-server
// 2026-10-31 起；旧 {code:int, msg} 信封已退役，解析不再识别）；Msg 取
// detail → title → code；TraceID 与访问日志同 id 可对账（对齐 TS SDK 的
// UiamApiError 与 @unilibs/rest 的 ProblemError）。
type APIError struct {
	HTTPStatus int
	Code       string
	Msg        string
	TraceID    string
	RawBody    string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("uiam: http %d (code %s): %s", e.HTTPStatus, e.Code, e.Msg)
	}
	return fmt.Sprintf("uiam: http %d: %s", e.HTTPStatus, e.Msg)
}

// TransportError 是非 2xx 之外的一切失败：连接失败、超时、响应体非 JSON 等。
type TransportError struct {
	Op  string
	Err error
}

func (e *TransportError) Error() string { return fmt.Sprintf("uiam: %s: %v", e.Op, e.Err) }
func (e *TransportError) Unwrap() error { return e.Err }

// problemEnvelope 是 problem+json 错误体（RFC 9457）的 wire 形状：
// {type,title,status,detail,instance,code,timestamp,trace_id?,upstream?,errors?,debug}。
// 判别式 = code 为非空 string（与 @unilibs/rest parseProblem 同口径：旧信封的
// 数值 code 在 Unmarshal 时即报错，天然不误认）；多余成员忽略。
type problemEnvelope struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail"`
	Instance  string `json:"instance"`
	Code      string `json:"code"`
	Timestamp string `json:"timestamp"`
	TraceID   string `json:"trace_id"`
	Debug     string `json:"debug"`
}

// parseAPIError 从非 2xx 响应体解析 APIError；body 非 problem+json（网关裸
// 文本、退役旧信封）时退化为只带 HTTPStatus 与 RawBody 的 APIError（不丢状态码）。
// OAuth2/OIDC 端点（RFC 6749）错误体为 {"error": "...", "error_description": "..."}，
// 归一到同一 APIError：Code=error，Msg=error_description。
func parseAPIError(status int, body []byte) *APIError {
	ae := &APIError{HTTPStatus: status, RawBody: string(body)}
	var p problemEnvelope
	var e oauthErrorEnvelope
	if err := json.Unmarshal(body, &p); err == nil && p.Code != "" {
		ae.Code = p.Code
		ae.TraceID = p.TraceID
		ae.Msg = p.Detail
		if ae.Msg == "" {
			ae.Msg = p.Title
		}
		if ae.Msg == "" {
			ae.Msg = p.Code
		}
	} else if json.Unmarshal(body, &e) == nil && e.Error != "" {
		ae.Code = e.Error
		ae.Msg = e.ErrorDescription
	}
	if ae.Msg == "" {
		ae.Msg = string(body)
	}
	return ae
}

// oauthErrorEnvelope 是 RFC 6749 §5.2 错误体的 wire 形状（/oidc/token 等
// 表单端点；判别式 = error 为非空 string）。
type oauthErrorEnvelope struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}
