package wedoc

import "github.com/shuaidd/wecom-core/types/common"

// ==================== 上传文档图片 ====================

// ImageUploadRequest 上传文档图片请求
type ImageUploadRequest struct {
	DocID         string `json:"docid"`          // 文档ID，通过新建文档接口创建后获得
	Base64Content string `json:"base64_content"` // base64之后的图片内容
}

// ImageUploadResponse 上传文档图片响应
type ImageUploadResponse struct {
	common.Response
	URL    string `json:"url"`    // 图片的url
	Height int64  `json:"height"` // 图片的高
	Width  int64  `json:"width"`  // 图片的宽
	Size   int64  `json:"size"`   // 图片的大小
}

// ==================== 上传文档文件 ====================

// FileUploadRequest 上传文档文件请求
// 文件大小上限为10M，更大的文件使用分块上传接口
type FileUploadRequest struct {
	DocID             string `json:"docid"`               // 文档id，通过新建文档接口创建后获得
	FileName          string `json:"file_name"`           // 文件名字，最多255个字符，英文算1个，汉字算2个
	FileBase64Content string `json:"file_base64_content"` // 文件内容base64，不需要添加数据类型描述信息
}

// FileUploadResponse 上传文档文件响应
type FileUploadResponse struct {
	common.Response
	FileURL string `json:"file_url"` // 新建文件的url
}

// FileUploadInitRequest 分块上传文档文件初始化请求
// 分块大小固定为2M（2097152字节），block_sha为分块累积sha1值，按分块顺序填入数组
type FileUploadInitRequest struct {
	DocID    string   `json:"docid"`     // 文档id，通过新建文档接口创建后获得
	FileName string   `json:"file_name"` // 文件名字
	Size     uint64   `json:"size"`      // 文件大小，最大支持20G
	BlockSHA []string `json:"block_sha"` // 文件分块累积sha值，按分块顺序填入数组
}

// FileUploadInitResponse 分块上传文档文件初始化响应
type FileUploadInitResponse struct {
	common.Response
	HitExist  bool   `json:"hit_exist"`            // 是否命中秒传
	UploadKey string `json:"upload_key,omitempty"` // 文件上传凭证，不命中秒传时返回，作为分块上传参数
	FileURL   string `json:"file_url,omitempty"`   // 命中秒传时返回，此时上传流程完成
}

// FileUploadPartRequest 分块上传文档文件请求
type FileUploadPartRequest struct {
	UploadKey         string `json:"upload_key"`          // 文件上传凭证，分块上传初始化返回
	Index             int32  `json:"index"`               // 文件分块号，文件内容按2M分块，从1开始
	FileBase64Content string `json:"file_base64_content"` // 分块的文件内容base64
}

// FileUploadPartResponse 分块上传文档文件响应
type FileUploadPartResponse struct {
	common.Response
}

// FileUploadFinishRequest 分块上传完成请求
type FileUploadFinishRequest struct {
	UploadKey string `json:"upload_key"` // 文件上传凭证，分块上传初始化返回
}

// FileUploadFinishResponse 分块上传完成响应
type FileUploadFinishResponse struct {
	common.Response
	FileURL string `json:"file_url"` // 文件url
}
