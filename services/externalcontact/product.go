package externalcontact

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/common"
	"github.com/shuaidd/wecom-core/types/externalcontact"
)

const (
	externalcontactAddProductAlbumURL     = "/cgi-bin/externalcontact/add_product_album"
	externalcontactDeleteProductAlbumURL  = "/cgi-bin/externalcontact/delete_product_album"
	externalcontactGetProductAlbumListURL = "/cgi-bin/externalcontact/get_product_album_list"
	externalcontactGetProductAlbumURL     = "/cgi-bin/externalcontact/get_product_album"
	externalcontactUpdateProductAlbumURL  = "/cgi-bin/externalcontact/update_product_album"
)

// AddProductAlbum 创建商品图册
// 企业和第三方应用可以通过此接口增加商品
// 文档: https://developer.work.weixin.qq.com/document/path/95096
func (s *Service) AddProductAlbum(ctx context.Context, req *externalcontact.AddProductAlbumRequest) (*externalcontact.AddProductAlbumResponse, error) {
	return client.PostAndUnmarshal[externalcontact.AddProductAlbumResponse](s.client, ctx, externalcontactAddProductAlbumURL, req)
}

// GetProductAlbum 获取商品图册
// 企业和第三方应用可以通过此接口获取商品信息
// 文档: https://developer.work.weixin.qq.com/document/path/95096
func (s *Service) GetProductAlbum(ctx context.Context, req *externalcontact.GetProductAlbumRequest) (*externalcontact.GetProductAlbumResponse, error) {
	return client.PostAndUnmarshal[externalcontact.GetProductAlbumResponse](s.client, ctx, externalcontactGetProductAlbumURL, req)
}

// GetProductAlbumList 获取商品图册列表
// 企业和第三方应用可以通过此接口导出商品
// 文档: https://developer.work.weixin.qq.com/document/path/95096
func (s *Service) GetProductAlbumList(ctx context.Context, req *externalcontact.GetProductAlbumListRequest) (*externalcontact.GetProductAlbumListResponse, error) {
	return client.PostAndUnmarshal[externalcontact.GetProductAlbumListResponse](s.client, ctx, externalcontactGetProductAlbumListURL, req)
}

// UpdateProductAlbum 编辑商品图册
// 企业和第三方应用可以通过此接口修改商品信息
// 文档: https://developer.work.weixin.qq.com/document/path/95096
func (s *Service) UpdateProductAlbum(ctx context.Context, req *externalcontact.UpdateProductAlbumRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, externalcontactUpdateProductAlbumURL, req)
	return err
}

// DeleteProductAlbum 删除商品图册
// 企业和第三方应用可以通过此接口删除商品信息
// 文档: https://developer.work.weixin.qq.com/document/path/95096
func (s *Service) DeleteProductAlbum(ctx context.Context, req *externalcontact.DeleteProductAlbumRequest) error {
	_, err := client.PostAndUnmarshal[common.Response](s.client, ctx, externalcontactDeleteProductAlbumURL, req)
	return err
}
