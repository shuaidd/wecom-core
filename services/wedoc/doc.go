package wedoc

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/common"
	"github.com/shuaidd/wecom-core/types/wedoc"
)

const (
	wedocCreateDocURL      = "/cgi-bin/wedoc/create_doc"
	wedocGetDocBaseInfoURL = "/cgi-bin/wedoc/get_doc_base_info"
	wedocDelDocURL         = "/cgi-bin/wedoc/del_doc"
	wedocRenameDocURL      = "/cgi-bin/wedoc/rename_doc"
	wedocDocShareURL       = "/cgi-bin/wedoc/doc_share"
)

// CreateDoc 新建文档
// 该接口用于新建文档、表格及智能表格
func (s *Service) CreateDoc(ctx context.Context, req *wedoc.CreateDocRequest) (*wedoc.CreateDocResponse, error) {
	return client.PostAndUnmarshal[wedoc.CreateDocResponse](s.client, ctx, wedocCreateDocURL, req)
}

// GetDocBaseInfo 获取文档基础信息
// 该接口用于获取指定文档、表格、智能表格及收集表的基础信息
func (s *Service) GetDocBaseInfo(ctx context.Context, req *wedoc.GetDocBaseInfoRequest) (*wedoc.GetDocBaseInfoResponse, error) {
	return client.PostAndUnmarshal[wedoc.GetDocBaseInfoResponse](s.client, ctx, wedocGetDocBaseInfoURL, req)
}

// DeleteDoc 删除文档
// 该接口用于删除指定文档、表格、智能表格及收集表
func (s *Service) DeleteDoc(ctx context.Context, req *wedoc.DeleteDocRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, wedocDelDocURL, req)
	return err
}

// RenameDoc 重命名文档
// 该接口用于对指定文档、表格、智能表格及收集表进行重命名
func (s *Service) RenameDoc(ctx context.Context, req *wedoc.RenameDocRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, wedocRenameDocURL, req)
	return err
}

// ShareDoc 分享文档
// 该接口用于获取文档、表格、智能表格及收集表的分享链接
func (s *Service) ShareDoc(ctx context.Context, req *wedoc.ShareDocRequest) (*wedoc.ShareDocResponse, error) {
	return client.PostAndUnmarshal[wedoc.ShareDocResponse](s.client, ctx, wedocDocShareURL, req)
}
