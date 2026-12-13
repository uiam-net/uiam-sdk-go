package account

// ---- 用户面数字员工目录 DTO（fixtures userportal/UserAgentResp.json）----

// UserAgentResponse 是「我名下数字员工」列表项（服务端 UserAgentResp，
// GET /v1/user/agents 单行投影：agent_uuid 数字员工档案 uuid、membership_uuid
// 底层 AGENT 成员关系 uuid——JIT 访问申请的目标引用；autonomy_level
// L0_READONLY/L1_SUPERVISED/L2_BOUNDED/L3_AUTONOMOUS；hosting_mode
// STANDALONE_CLIENT/PLATFORM_HOSTED。五字段上游均可空，omitempty 跟随）。
//
// 注意：对应端点的客户端方法尚未挂出（UserClient 自助子客户端集合被
// dual_entry_test 白名单精确钉死，扩面需单独批次）；本类型先行镜像 wire
// 形状，由钉形测试防漂移。
type UserAgentResponse struct {
	AgentUUID      string `json:"agent_uuid,omitempty"`
	Name           string `json:"name,omitempty"`
	MembershipUUID string `json:"membership_uuid,omitempty"`
	AutonomyLevel  string `json:"autonomy_level,omitempty"`
	HostingMode    string `json:"hosting_mode,omitempty"`
}
