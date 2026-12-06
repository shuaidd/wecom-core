package checkin

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/checkin"
	"github.com/shuaidd/wecom-core/types/common"
)

const (
	hardwareGetHardwareCheckinDataURL      = "/cgi-bin/hardware/get_hardware_checkin_data"
	checkinAddCheckinOptionURL             = "/cgi-bin/checkin/add_checkin_option"
	checkinAddCheckinRecordURL             = "/cgi-bin/checkin/add_checkin_record"
	checkinAddcheckinuserfaceURL           = "/cgi-bin/checkin/addcheckinuserface"
	checkinClearCheckinOptionArrayFieldURL = "/cgi-bin/checkin/clear_checkin_option_array_field"
	checkinDelCheckinOptionURL             = "/cgi-bin/checkin/del_checkin_option"
	checkinGetcheckinDaydataURL            = "/cgi-bin/checkin/getcheckin_daydata"
	checkinGetcheckinMonthdataURL          = "/cgi-bin/checkin/getcheckin_monthdata"
	checkinGetcheckindataURL               = "/cgi-bin/checkin/getcheckindata"
	checkinGetcheckinoptionURL             = "/cgi-bin/checkin/getcheckinoption"
	checkinGetcheckinschedulistURL         = "/cgi-bin/checkin/getcheckinschedulist"
	checkinGetcorpcheckinoptionURL         = "/cgi-bin/checkin/getcorpcheckinoption"
	checkinPunchCorrectionURL              = "/cgi-bin/checkin/punch_correction"
	checkinSetcheckinschedulistURL         = "/cgi-bin/checkin/setcheckinschedulist"
	checkinUpdateCheckinOptionURL          = "/cgi-bin/checkin/update_checkin_option"
)

// Service 打卡相关接口服务
type Service struct {
	client *client.Client
}

// NewService 创建打卡服务
func NewService(c *client.Client) *Service {
	return &Service{client: c}
}

// Request / Response types 已移动到 types/checkin 包，服务中仅引用 types。
// 详见: types/checkin/checkin.go

//
// Methods: 调用内部 client 并返回对应类型
//

// SetCheckinScheduleList 为打卡人员排班
func (s *Service) SetCheckinScheduleList(ctx context.Context, req *checkin.SetCheckinScheduleListRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinSetcheckinschedulistURL, req)
	return err
}

// PunchCorrection 为打卡人员补卡
func (s *Service) PunchCorrection(ctx context.Context, req *checkin.PunchCorrectionRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinPunchCorrectionURL, req)
	return err
}

// AddCheckinUserFace 录入人脸信息
func (s *Service) AddCheckinUserFace(ctx context.Context, req *checkin.AddCheckinUserFaceRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinAddcheckinuserfaceURL, req)
	return err
}

// AddCheckinRecord 添加打卡记录
func (s *Service) AddCheckinRecord(ctx context.Context, req *checkin.AddCheckinRecordRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinAddCheckinRecordURL, req)
	return err
}

// AddCheckinOption 创建打卡规则
func (s *Service) AddCheckinOption(ctx context.Context, req *checkin.AddCheckinOptionRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinAddCheckinOptionURL, req)
	return err
}

// UpdateCheckinOption 修改打卡规则
func (s *Service) UpdateCheckinOption(ctx context.Context, req *checkin.UpdateCheckinOptionRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinUpdateCheckinOptionURL, req)
	return err
}

// ClearCheckinOptionArrayField 清空打卡规则数组元素
func (s *Service) ClearCheckinOptionArrayField(ctx context.Context, req *checkin.ClearCheckinOptionArrayFieldRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinClearCheckinOptionArrayFieldURL, req)
	return err
}

// DeleteCheckinOption 删除打卡规则
func (s *Service) DeleteCheckinOption(ctx context.Context, req *checkin.DeleteCheckinOptionRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, checkinDelCheckinOptionURL, req)
	return err
}

// GetCorpCheckinOption 获取企业所有打卡规则
func (s *Service) GetCorpCheckinOption(ctx context.Context) (*checkin.GetCorpCheckinOptionResponse, error) {
	return client.PostAndUnmarshal[checkin.GetCorpCheckinOptionResponse](s.client, ctx, checkinGetcorpcheckinoptionURL, nil)
}

// GetCheckinOption 获取员工打卡规则
func (s *Service) GetCheckinOption(ctx context.Context, req *checkin.GetCheckinOptionRequest) (*checkin.GetCheckinOptionResponse, error) {
	return client.PostAndUnmarshal[checkin.GetCheckinOptionResponse](s.client, ctx, checkinGetcheckinoptionURL, req)
}

// GetCheckinScheduleList 获取打卡人员排班信息
func (s *Service) GetCheckinScheduleList(ctx context.Context, req *checkin.GetCheckinScheduleListRequest) (*checkin.GetCheckinScheduleListResponse, error) {
	return client.PostAndUnmarshal[checkin.GetCheckinScheduleListResponse](s.client, ctx, checkinGetcheckinschedulistURL, req)
}

// GetCheckinDayData 获取打卡日报数据
func (s *Service) GetCheckinDayData(ctx context.Context, req *checkin.GetCheckinDayDataRequest) (*checkin.GetCheckinDayDataResponse, error) {
	return client.PostAndUnmarshal[checkin.GetCheckinDayDataResponse](s.client, ctx, checkinGetcheckinDaydataURL, req)
}

// GetCheckinMonthData 获取打卡月报数据
func (s *Service) GetCheckinMonthData(ctx context.Context, req *checkin.GetCheckinMonthDataRequest) (*checkin.GetCheckinMonthDataResponse, error) {
	return client.PostAndUnmarshal[checkin.GetCheckinMonthDataResponse](s.client, ctx, checkinGetcheckinMonthdataURL, req)
}

// GetCheckinData 获取打卡记录数据
func (s *Service) GetCheckinData(ctx context.Context, req *checkin.GetCheckinDataRequest) (*checkin.GetCheckinDataResponse, error) {
	return client.PostAndUnmarshal[checkin.GetCheckinDataResponse](s.client, ctx, checkinGetcheckindataURL, req)
}

// GetHardwareCheckinData 获取设备打卡数据
func (s *Service) GetHardwareCheckinData(ctx context.Context, req *checkin.GetHardwareCheckinDataRequest) (*checkin.GetHardwareCheckinDataResponse, error) {
	return client.PostAndUnmarshal[checkin.GetHardwareCheckinDataResponse](s.client, ctx, hardwareGetHardwareCheckinDataURL, req)
}
