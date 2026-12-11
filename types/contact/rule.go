package contact

import "github.com/shuaidd/wecom-core/types/common"

// ==================== 通讯录查看权限（隐藏规则） ====================

// 通讯录查看权限规则类型
const (
	ContactRuleTypeHide          = 1 // 隐藏部门/成员
	ContactRuleTypeLimitExternal = 2 // 限制查看外部门
	ContactRuleTypeLimitAll      = 3 // 限制查看所有人
)

// ContactRuleScope 通讯录规则范围（成员/部门/标签）
type ContactRuleScope struct {
	UserIDs  []string `json:"userid,omitempty"`  // 成员ID列表，最多1000个成员
	PartyIDs []int    `json:"partyid,omitempty"` // 部门ID列表，最多100个部门
	TagIDs   []int    `json:"tagid,omitempty"`   // 标签ID列表，最多100个标签
}

// ContactRule 通讯录查看权限规则
type ContactRule struct {
	RuleID                int64             `json:"rule_id,omitempty"`                 // 规则唯一标识，创建时无需填写，更新时必填
	RuleType              int               `json:"rule_type"`                         // 规则类型：1-隐藏部门/成员；2-限制查看外部门；3-限制查看所有人，规则类型不能更新
	Range                 *ContactRuleScope `json:"range"`                             // 规则目标范围，被隐藏或受限的部门、成员、标签
	Whitelist             *ContactRuleScope `json:"whitelist,omitempty"`               // 白名单范围，允许查看的部门、成员、标签
	Exclude               *ContactRuleScope `json:"exclude,omitempty"`                 // 排除名单范围，不受该规则限制的部门、成员、标签，限制查看外部门/所有人时使用
	IsAllowedSearch       *bool             `json:"is_allowed_search,omitempty"`       // 是否允许搜索，限制查看外部门/所有人时使用
	IsAllowedConversation *bool             `json:"is_allowed_conversation,omitempty"` // 是否允许会话，限制查看外部门/所有人时使用
}

// CreateContactRulesRequest 创建通讯录查看权限规则请求，最多支持100条规则
type CreateContactRulesRequest struct {
	Rules []ContactRule `json:"rules"`
}

// CreateContactRulesResponse 创建通讯录查看权限规则响应
type CreateContactRulesResponse struct {
	common.Response
	RuleIDs []int64 `json:"rule_ids"` // 创建成功后生成的规则ID列表，与请求rules顺序对应
}

// ListContactRulesResponse 读取通讯录查看权限规则列表响应
type ListContactRulesResponse struct {
	common.Response
	Rules []ContactRule `json:"rules"` // 通讯录隐藏规则列表
}

// UpdateContactRulesRequest 修改通讯录查看权限规则请求，每条规则必须携带rule_id，最多支持100条
type UpdateContactRulesRequest struct {
	Rules []ContactRule `json:"rules"`
}

// UpdateContactRulesResponse 修改通讯录查看权限规则响应
type UpdateContactRulesResponse struct {
	common.Response
	Rules []ContactRule `json:"rules,omitempty"` // 修改后的规则列表
}

// DeleteContactRulesRequest 删除通讯录查看权限规则请求，最多支持100个规则ID
type DeleteContactRulesRequest struct {
	RuleIDs []int64 `json:"rule_ids"`
}

// DeleteContactRulesResponse 删除通讯录查看权限规则响应
type DeleteContactRulesResponse struct {
	common.Response
}
