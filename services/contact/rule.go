package contact

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/contact"
)

const (
	contactRuleCreateURL = "/cgi-bin/contactrule/create"
	contactRuleListURL   = "/cgi-bin/contactrule/list"
	contactRuleUpdateURL = "/cgi-bin/contactrule/update"
	contactRuleDeleteURL = "/cgi-bin/contactrule/delete"
)

// CreateContactRules 批量创建通讯录查看权限规则
// 仅通讯录同步应用的access_token可调用
// 文档: https://developer.work.weixin.qq.com/document/path/61404
func (s *Service) CreateContactRules(ctx context.Context, req *contact.CreateContactRulesRequest) (*contact.CreateContactRulesResponse, error) {
	return client.PostAndUnmarshal[contact.CreateContactRulesResponse](s.client, ctx, contactRuleCreateURL, req)
}

// ListContactRules 读取通讯录查看权限规则列表
// 仅通讯录同步应用的access_token可调用
// 文档: https://developer.work.weixin.qq.com/document/path/61405
func (s *Service) ListContactRules(ctx context.Context) (*contact.ListContactRulesResponse, error) {
	return client.PostAndUnmarshal[contact.ListContactRulesResponse](s.client, ctx, contactRuleListURL, nil)
}

// UpdateContactRules 批量修改通讯录查看权限规则，每条规则必须携带rule_id
// 仅通讯录同步应用的access_token可调用
// 文档: https://developer.work.weixin.qq.com/document/path/61407
func (s *Service) UpdateContactRules(ctx context.Context, req *contact.UpdateContactRulesRequest) (*contact.UpdateContactRulesResponse, error) {
	return client.PostAndUnmarshal[contact.UpdateContactRulesResponse](s.client, ctx, contactRuleUpdateURL, req)
}

// DeleteContactRules 根据规则ID批量删除通讯录查看权限规则
// 仅通讯录同步应用的access_token可调用
// 文档: https://developer.work.weixin.qq.com/document/path/61408
func (s *Service) DeleteContactRules(ctx context.Context, req *contact.DeleteContactRulesRequest) error {
	_, err := client.PostAndUnmarshal[contact.DeleteContactRulesResponse](s.client, ctx, contactRuleDeleteURL, req)
	return err
}
