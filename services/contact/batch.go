package contact

import (
	"context"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/types/contact"
)

const (
	batchGetresultURL          = "/cgi-bin/batch/getresult"
	batchReplacepartyURL       = "/cgi-bin/batch/replaceparty"
	batchReplaceuserURL        = "/cgi-bin/batch/replaceuser"
	batchSyncuserURL           = "/cgi-bin/batch/syncuser"
	batchOpenuseridToUseridURL = "/cgi-bin/batch/openuserid_to_userid"
)

// SyncUsers 增量更新成员
// 文档: https://developer.work.weixin.qq.com/document/path/90980
func (s *Service) SyncUsers(ctx context.Context, req *contact.SyncUsersRequest) (string, error) {
	result, err := client.PostAndUnmarshal[contact.SyncUsersResponse](s.client, ctx, batchSyncuserURL, req)
	if err != nil {
		return "", err
	}

	return result.JobID, nil
}

// ReplaceUsers 全量覆盖成员
// 文档: https://developer.work.weixin.qq.com/document/path/90981
func (s *Service) ReplaceUsers(ctx context.Context, req *contact.ReplaceUsersRequest) (string, error) {
	result, err := client.PostAndUnmarshal[contact.ReplaceUsersResponse](s.client, ctx, batchReplaceuserURL, req)
	if err != nil {
		return "", err
	}

	return result.JobID, nil
}

// ReplaceDepartments 全量覆盖部门
// 文档: https://developer.work.weixin.qq.com/document/path/90982
func (s *Service) ReplaceDepartments(ctx context.Context, req *contact.ReplaceDepartmentsRequest) (string, error) {
	result, err := client.PostAndUnmarshal[contact.ReplaceDepartmentsResponse](s.client, ctx, batchReplacepartyURL, req)
	if err != nil {
		return "", err
	}

	return result.JobID, nil
}

// GetBatchResult 获取异步任务结果
// 文档: https://developer.work.weixin.qq.com/document/path/90983
func (s *Service) GetBatchResult(ctx context.Context, jobID string) (*contact.GetBatchResultResponse, error) {
	query := client.BuildQuery("jobid", jobID)

	return client.GetAndUnmarshal[contact.GetBatchResultResponse](s.client, ctx, batchGetresultURL, query)
}

// OpenUserIDToUserID 将密文open_userid转换为明文userid
// 需要使用自建应用的access_token，成员需要在access_token所对应应用的可见范围内
// 文档: https://developer.work.weixin.qq.com/document/path/61328
func (s *Service) OpenUserIDToUserID(ctx context.Context, req *contact.OpenUserIDToUserIDRequest) (*contact.OpenUserIDToUserIDResponse, error) {
	return client.PostAndUnmarshal[contact.OpenUserIDToUserIDResponse](s.client, ctx, batchOpenuseridToUseridURL, req)
}
