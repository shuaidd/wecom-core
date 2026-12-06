package externalpay

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/externalpay"
)

const (
	miniapppayApplyMchURL           = "/cgi-bin/miniapppay/apply_mch"
	miniapppayGetApplymentStatusURL = "/cgi-bin/miniapppay/get_applyment_status"
	externalpayGetBillListURL       = "/cgi-bin/externalpay/get_bill_list"
	externalpayGetFundFlowURL       = "/cgi-bin/externalpay/get_fund_flow"
	externalpayGetPaymentInfoURL    = "/cgi-bin/externalpay/get_payment_info"
	externalpayGetmerchantURL       = "/cgi-bin/externalpay/getmerchant"
	externalpaySetMchUseScopeURL    = "/cgi-bin/externalpay/set_mch_use_scope"
)

type Service struct {
	client *client.Client
}

func NewService(c *client.Client) *Service {
	return &Service{client: c}
}

func (s *Service) UploadImage(ctx context.Context, imageData []byte, contentType string) (*externalpay.UploadImageResponse, error) {
	return client.PostMultipartAndUnmarshal[externalpay.UploadImageResponse](s.client, ctx, "/cgi-bin/miniapppay/upload_image", imageData, contentType)
}

func (s *Service) GetMerchant(ctx context.Context, req *externalpay.GetMerchantRequest) (*externalpay.GetMerchantResponse, error) {
	return client.PostAndUnmarshal[externalpay.GetMerchantResponse](s.client, ctx, externalpayGetmerchantURL, req)
}

func (s *Service) SetMchUseScope(ctx context.Context, req *externalpay.SetMchUseScopeRequest) (*externalpay.SetMchUseScopeResponse, error) {
	return client.PostAndUnmarshal[externalpay.SetMchUseScopeResponse](s.client, ctx, externalpaySetMchUseScopeURL, req)
}

func (s *Service) GetFundFlow(ctx context.Context, req *externalpay.GetFundFlowRequest) (*externalpay.GetFundFlowResponse, error) {
	return client.PostAndUnmarshal[externalpay.GetFundFlowResponse](s.client, ctx, externalpayGetFundFlowURL, req)
}

func (s *Service) GetBillList(ctx context.Context, req *externalpay.GetBillListRequest) (*externalpay.GetBillListResponse, error) {
	return client.PostAndUnmarshal[externalpay.GetBillListResponse](s.client, ctx, externalpayGetBillListURL, req)
}

func (s *Service) GetPaymentInfo(ctx context.Context, req *externalpay.GetPaymentInfoRequest) (*externalpay.GetPaymentInfoResponse, error) {
	return client.PostAndUnmarshal[externalpay.GetPaymentInfoResponse](s.client, ctx, externalpayGetPaymentInfoURL, req)
}

func (s *Service) ApplyMch(ctx context.Context, req *externalpay.ApplyMchRequest) (*externalpay.ApplyMchResponse, error) {
	return client.PostAndUnmarshal[externalpay.ApplyMchResponse](s.client, ctx, miniapppayApplyMchURL, req)
}

func (s *Service) GetApplymentStatus(ctx context.Context, req *externalpay.GetApplymentStatusRequest) (*externalpay.GetApplymentStatusResponse, error) {
	return client.PostAndUnmarshal[externalpay.GetApplymentStatusResponse](s.client, ctx, miniapppayGetApplymentStatusURL, req)
}
