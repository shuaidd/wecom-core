package agent

import (
	"context"
	"fmt"
	"net/url"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/agent"
)

const (
	GentGetURL  = "/cgi-bin/agent/get"
	GentListURL = "/cgi-bin/agent/list"
	GentSetURL  = "/cgi-bin/agent/set"
)

// Get 获取指定的应用详情
func (s *Service) Get(ctx context.Context, agentID int) (*agent.GetAgentResponse, error) {
	query := url.Values{}
	query.Set("agentid", fmt.Sprintf("%d", agentID))

	return client.GetAndUnmarshal[agent.GetAgentResponse](s.client, ctx, GentGetURL, query)
}

// List 获取access_token对应的应用列表
func (s *Service) List(ctx context.Context) (*agent.ListAgentResponse, error) {
	return client.GetAndUnmarshal[agent.ListAgentResponse](s.client, ctx, GentListURL, nil)
}

// Set 设置应用
func (s *Service) Set(ctx context.Context, req *agent.SetAgentRequest) error {
	_, err := client.PostAndUnmarshal[agent.SetAgentResponse](s.client, ctx, GentSetURL, req)
	return err
}
