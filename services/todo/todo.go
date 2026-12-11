package todo

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/todo"
)

const (
	todoGetURL    = "/cgi-bin/todo/get"
	todoUpdateURL = "/cgi-bin/todo/update"
)

// Service 待办服务
type Service struct {
	client *client.Client
}

// NewService 创建待办服务实例
func NewService(c *client.Client) *Service {
	return &Service{client: c}
}

// GetTodo 获取指定的待办详情
// 文档: https://developer.work.weixin.qq.com/document/path/61341
func (s *Service) GetTodo(ctx context.Context, req *todo.GetTodoRequest) (*todo.GetTodoResponse, error) {
	return client.PostAndUnmarshal[todo.GetTodoResponse](s.client, ctx, todoGetURL, req)
}

// UpdateTodo 修改指定的待办信息，支持修改待办整体状态、待办参与人及其状态
// 调用应用的可见范围需要包含根部门，仅允许修改当前应用创建的待办
// 文档: https://developer.work.weixin.qq.com/document/path/61393
func (s *Service) UpdateTodo(ctx context.Context, req *todo.UpdateTodoRequest) error {
	_, err := client.PostAndUnmarshal[todo.UpdateTodoResponse](s.client, ctx, todoUpdateURL, req)
	return err
}
