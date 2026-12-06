package wedoc

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/common"
	"github.com/shuaidd/wecom-core/types/wedoc"
)

const (
	wedocCreateFormURL       = "/cgi-bin/wedoc/create_form"
	wedocGetFormInfoURL      = "/cgi-bin/wedoc/get_form_info"
	wedocModifyFormURL       = "/cgi-bin/wedoc/modify_form"
	wedocGetFormAnswerURL    = "/cgi-bin/wedoc/get_form_answer"
	wedocGetFormStatisticURL = "/cgi-bin/wedoc/get_form_statistic"
)

// CreateForm 创建收集表
// 该接口用于创建收集表
func (s *Service) CreateForm(ctx context.Context, req *wedoc.CreateFormRequest) (*wedoc.CreateFormResponse, error) {
	return client.PostAndUnmarshal[wedoc.CreateFormResponse](s.client, ctx, wedocCreateFormURL, req)
}

// GetFormInfo 获取收集表信息
// 该接口用于读取收集表的信息
func (s *Service) GetFormInfo(ctx context.Context, req *wedoc.GetFormInfoRequest) (*wedoc.GetFormInfoResponse, error) {
	return client.PostAndUnmarshal[wedoc.GetFormInfoResponse](s.client, ctx, wedocGetFormInfoURL, req)
}

// ModifyForm 编辑收集表
// 该接口用于编辑收集表
func (s *Service) ModifyForm(ctx context.Context, req *wedoc.ModifyFormRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, wedocModifyFormURL, req)
	return err
}

// GetFormAnswer 读取收集表答案
// 该接口用于读取收集表的答案
func (s *Service) GetFormAnswer(ctx context.Context, req *wedoc.GetFormAnswerRequest) (*wedoc.GetFormAnswerResponse, error) {
	return client.PostAndUnmarshal[wedoc.GetFormAnswerResponse](s.client, ctx, wedocGetFormAnswerURL, req)
}

// GetFormStatistic 收集表的统计信息查询
// 该接口用于获取收集表的统计信息、已回答成员列表和未回答成员列表
func (s *Service) GetFormStatistic(ctx context.Context, req *wedoc.GetFormStatisticRequest) (*wedoc.GetFormStatisticResponse, error) {
	return client.PostAndUnmarshal[wedoc.GetFormStatisticResponse](s.client, ctx, wedocGetFormStatisticURL, req)
}
