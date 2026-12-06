package miniapppay

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/miniapppay"
)

const (
	miniapppayGetRefundDetailURL = "/cgi-bin/miniapppay/get_refund_detail"
	miniapppayRefundURL          = "/cgi-bin/miniapppay/refund"
)

func (s *Service) Refund(ctx context.Context, req *miniapppay.RefundRequest) (*miniapppay.RefundResponse, error) {
	return client.PostAndUnmarshal[miniapppay.RefundResponse](s.client, ctx, miniapppayRefundURL, req)
}

func (s *Service) GetRefund(ctx context.Context, req *miniapppay.GetRefundRequest) (*miniapppay.GetRefundResponse, error) {
	return client.PostAndUnmarshal[miniapppay.GetRefundResponse](s.client, ctx, miniapppayGetRefundDetailURL, req)
}
