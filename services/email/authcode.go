package email

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/email"
)

const (
	publicmailGetAuthCodeListURL = "/cgi-bin/exmail/publicmail/get_auth_code_list"
	publicmailDeleteAuthCodeURL  = "/cgi-bin/exmail/publicmail/delete_auth_code"
)

// GetAuthCodeList 获取客户端专用密码列表
func (s *Service) GetAuthCodeList(ctx context.Context, publicMailID uint32) (*email.GetAuthCodeListResponse, error) {
	req := &email.GetAuthCodeListRequest{
		ID: publicMailID,
	}
	return client.PostAndUnmarshal[email.GetAuthCodeListResponse](s.client, ctx, publicmailGetAuthCodeListURL, req)
}

// DeleteAuthCode 删除客户端专用密码
func (s *Service) DeleteAuthCode(ctx context.Context, publicMailID, authCodeID uint32) (*email.DeleteAuthCodeResponse, error) {
	req := &email.DeleteAuthCodeRequest{
		ID:         publicMailID,
		AuthCodeID: authCodeID,
	}
	return client.PostAndUnmarshal[email.DeleteAuthCodeResponse](s.client, ctx, publicmailDeleteAuthCodeURL, req)
}
