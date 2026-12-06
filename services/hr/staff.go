package hr

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/hr"
)

const (
	hrGetStaffInfoURL    = "/cgi-bin/hr/get_staff_info"
	hrUpdateStaffInfoURL = "/cgi-bin/hr/update_staff_info"
)

func (s *Service) GetStaffInfo(ctx context.Context, req *hr.GetStaffInfoRequest) (*hr.GetStaffInfoResponse, error) {
	return client.PostAndUnmarshal[hr.GetStaffInfoResponse](s.client, ctx, hrGetStaffInfoURL, req)
}

func (s *Service) UpdateStaffInfo(ctx context.Context, req *hr.UpdateStaffInfoRequest) (*hr.UpdateStaffInfoResponse, error) {
	return client.PostAndUnmarshal[hr.UpdateStaffInfoResponse](s.client, ctx, hrUpdateStaffInfoURL, req)
}
