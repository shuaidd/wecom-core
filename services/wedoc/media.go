package wedoc

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/wedoc"
)

const (
	wedocImageUploadURL      = "/cgi-bin/wedoc/image_upload"
	wedocFileUploadURL       = "/cgi-bin/wedoc/file_upload"
	wedocFileUploadInitURL   = "/cgi-bin/wedoc/file_upload_init"
	wedocFileUploadPartURL   = "/cgi-bin/wedoc/file_upload_part"
	wedocFileUploadFinishURL = "/cgi-bin/wedoc/file_upload_finish"
)

// ImageUpload 上传文档图片
// 该接口用于上传图片
func (s *Service) ImageUpload(ctx context.Context, req *wedoc.ImageUploadRequest) (*wedoc.ImageUploadResponse, error) {
	return client.PostAndUnmarshal[wedoc.ImageUploadResponse](s.client, ctx, wedocImageUploadURL, req)
}

// FileUpload 上传文档文件
// 文件大小上限为10M，更大的文件使用 FileUploadInit/FileUploadPart/FileUploadFinish 分块上传
// 文档: https://developer.work.weixin.qq.com/document/path/62456
func (s *Service) FileUpload(ctx context.Context, req *wedoc.FileUploadRequest) (*wedoc.FileUploadResponse, error) {
	return client.PostAndUnmarshal[wedoc.FileUploadResponse](s.client, ctx, wedocFileUploadURL, req)
}

// FileUploadInit 分块上传文档文件初始化
// 命中秒传时流程结束，直接返回file_url；否则返回upload_key用于后续分块上传
// 文档: https://developer.work.weixin.qq.com/document/path/62457
func (s *Service) FileUploadInit(ctx context.Context, req *wedoc.FileUploadInitRequest) (*wedoc.FileUploadInitResponse, error) {
	return client.PostAndUnmarshal[wedoc.FileUploadInitResponse](s.client, ctx, wedocFileUploadInitURL, req)
}

// FileUploadPart 分块上传文档文件
// 文件内容按2M分块，Index从1开始，可并发上传（并发数建议不超过10）
// 文档: https://developer.work.weixin.qq.com/document/path/62457
func (s *Service) FileUploadPart(ctx context.Context, req *wedoc.FileUploadPartRequest) (*wedoc.FileUploadPartResponse, error) {
	return client.PostAndUnmarshal[wedoc.FileUploadPartResponse](s.client, ctx, wedocFileUploadPartURL, req)
}

// FileUploadFinish 分块上传完成
// 上传完整时返回文件file_url
// 文档: https://developer.work.weixin.qq.com/document/path/62457
func (s *Service) FileUploadFinish(ctx context.Context, req *wedoc.FileUploadFinishRequest) (*wedoc.FileUploadFinishResponse, error) {
	return client.PostAndUnmarshal[wedoc.FileUploadFinishResponse](s.client, ctx, wedocFileUploadFinishURL, req)
}
