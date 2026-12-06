package wedoc

import (
	"github.com/shuaidd/wecom-core/internal/client"
)

// Service 微文档服务
type Service struct {
	client *client.Client
}

// NewService 创建微文档服务实例
func NewService(c *client.Client) *Service {
	return &Service{client: c}
}

// New 创建微文档服务实例
//
// Deprecated: 使用 NewService。
func New(c *client.Client) *Service {
	return NewService(c)
}
