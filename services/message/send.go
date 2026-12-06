package message

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/message"
)

const (
	messageSendURL = "/cgi-bin/message/send"
)

// Send 发送应用消息
// 文档: https://developer.work.weixin.qq.com/document/path/90236
func (s *Service) Send(ctx context.Context, req *message.SendMessageRequest) (*message.SendMessageResponse, error) {
	return client.PostAndUnmarshal[message.SendMessageResponse](s.client, ctx, messageSendURL, req)
}
