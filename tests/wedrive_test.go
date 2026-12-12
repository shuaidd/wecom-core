package tests

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/shuaidd/wecom-core"
	ierrors "github.com/shuaidd/wecom-core/internal/errors"
	wedriveSvc "github.com/shuaidd/wecom-core/services/wedrive"
	"github.com/shuaidd/wecom-core/types/wedrive"
)

// wedriveTestUserID 成员管理相关接口使用的成员 userid,
// 可通过环境变量 WECOM_TEST_USERID 覆盖。
func wedriveTestUserID() string {
	if v := os.Getenv("WECOM_TEST_USERID"); v != "" {
		return v
	}
	return "ShuaiDongDong"
}

// TestWedriveLifecycle 微盘全流程集成测试, 需要真实凭证 (WECOM_INTEGRATION=1),
// 按顺序覆盖 services/wedrive 的全部接口。空间由应用创建并在结束时解散, 不污染企业微盘:
//
//	空间: SpaceCreate → GetSpaceInfo → RenameSpace → SetSpaceSetting → ShareSpace
//	     → AddSpaceMembers → GetSpaceInfo(校验成员) → RemoveSpaceMembers → GetSpaceInfo(校验移除)
//	文件: CreateFile(文件夹/在线文档) → UploadFile → UploadInit/UploadPart/UploadFinish(分块)
//	     → ListFiles(根目录/子目录) → GetFileInfo → RenameFile → MoveFiles → ShareFile → DownloadFile
//	权限: AddFileMembers → GetFilePermission(校验成员) → RemoveFileMembers → GetFilePermission(校验移除)
//	     → SetFileSetting → SetFileSecureSetting(仅在线文档支持)
//	清理: DeleteFiles → DismissSpace(t.Cleanup 兜底, 中途失败也不残留测试空间)
//
// 官方文档要点:
//   - 根目录的 fatherid 传 spaceid
//   - file_create 的 file_type: 1:文件夹 3:文档 4:表格
//   - 成员权限 auth: 1:仅下载(仅浏览) 4:仅预览(专业版) 7:应用空间管理员
//   - 分块上传: 块大小固定 2M, block_sha 为分块累积 sha1; 单块文件(≤2M 即最后一块)的
//     累积 sha 就是整个文件的 sha1; 分块号 index 从 1 开始
//   - file_secure_setting 仅支持在线文档类型, 对普通上传文件调用会报错
func TestWedriveLifecycle(t *testing.T) {
	cli, err := wecom.Default()
	if err != nil {
		t.Fatalf("创建默认客户端失败: %+v", err)
	}

	ctx := context.Background()
	svc := cli.Wedrive
	userID := wedriveTestUserID()

	// 用时间戳区分每轮测试, 避免文件重名冲突与秒传误判
	tag := time.Now().Format("0102150405")
	spaceName := "wecom-core微盘测试-" + tag
	renamedSpaceName := spaceName + "-已重命名"
	folderName := "测试目录-" + tag
	docName := "测试在线文档-" + tag
	fileName := "集成测试-" + tag + ".txt"
	renamedFileName := "集成测试-重命名-" + tag + ".txt"
	chunkFileName := "分块上传-" + tag + ".bin"

	env := struct {
		spaceID  string
		folderID string
		docID    string
		fileID   string // 整传文件(重命名并移动到目录后)
		chunkID  string // 分块上传文件
	}{}

	// 兜底清理: 无论中途成败, 结束时解散测试空间(空间内残留文件一并删除)
	t.Cleanup(func() {
		if env.spaceID == "" {
			return
		}
		if err := svc.DismissSpace(ctx, &wedrive.SpaceDismissRequest{SpaceID: env.spaceID}); err != nil {
			t.Errorf("清理: 解散测试空间 %s 失败: %+v", env.spaceID, err)
		} else {
			t.Logf("清理: 测试空间 %s 已解散", env.spaceID)
		}
	})

	// 生成整传文件内容 (~30KB, 带时间戳头部保证每轮内容不同)
	fileContent := func() []byte {
		buf := bytes.NewBufferString(fmt.Sprintf("wecom-core 微盘集成测试 %s\n", tag))
		buf.Write(bytes.Repeat([]byte("微盘上传内容测试数据微盘上传内容测试数据"), 1000))
		return buf.Bytes()
	}()

	// ==================== 空间生命周期 ====================

	t.Run("SpaceCreate", func(t *testing.T) {
		resp, err := svc.SpaceCreate(ctx, &wedrive.SpaceCreateRequest{
			SpaceName: spaceName,
		})
		if err != nil {
			t.Fatalf("新建空间失败: %+v", err)
		}
		if resp.SpaceID == "" {
			t.Fatal("新建空间成功但 spaceid 为空")
		}
		env.spaceID = resp.SpaceID
		t.Logf("新建空间成功 spaceid=%s", env.spaceID)
	})

	t.Run("GetSpaceInfo", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		resp, err := svc.GetSpaceInfo(ctx, &wedrive.SpaceInfoRequest{SpaceID: env.spaceID})
		if err != nil {
			t.Fatalf("获取空间信息失败: %+v", err)
		}
		if resp.SpaceInfo == nil {
			t.Fatal("space_info 为空")
		}
		if resp.SpaceInfo.SpaceName != spaceName {
			t.Errorf("空间名称不匹配: 期望 %s 实际 %s", spaceName, resp.SpaceInfo.SpaceName)
		}
		t.Logf("空间信息: %+v", resp.SpaceInfo)
	})

	t.Run("RenameSpace", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		if err := svc.RenameSpace(ctx, &wedrive.SpaceRenameRequest{
			SpaceID:   env.spaceID,
			SpaceName: renamedSpaceName,
		}); err != nil {
			t.Fatalf("重命名空间失败: %+v", err)
		}
		resp, err := svc.GetSpaceInfo(ctx, &wedrive.SpaceInfoRequest{SpaceID: env.spaceID})
		if err != nil {
			t.Fatalf("重命名后获取空间信息失败: %+v", err)
		}
		if resp.SpaceInfo == nil || resp.SpaceInfo.SpaceName != renamedSpaceName {
			t.Errorf("重命名后空间名称不匹配: 期望 %s 实际 %+v", renamedSpaceName, resp.SpaceInfo)
		}
	})

	t.Run("SetSpaceSetting", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		// 仅设置非专业版字段: 通过链接加入无需审批(关)、文件默认查看范围(仅成员)、禁止分享到企业外(关)
		noApprove := false
		banExternal := false
		fileScope := uint32(1)
		if err := svc.SetSpaceSetting(ctx, &wedrive.SpaceSettingRequest{
			SpaceID:           env.spaceID,
			ShareURLNoApprove: &noApprove,
			BanShareExternal:  &banExternal,
			DefaultFileScope:  &fileScope,
		}); err != nil {
			t.Fatalf("修改空间安全设置失败: %+v", err)
		}
	})

	t.Run("ShareSpace", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		resp, err := svc.ShareSpace(ctx, &wedrive.SpaceShareRequest{SpaceID: env.spaceID})
		if err != nil {
			if ierrors.GetErrorCode(err) == 640028 {
				// 企业(或空间)设置禁用了空间分享链接, 属环境约束而非 SDK 问题
				t.Skipf("空间分享链接被禁用 (640028): %v", err)
			}
			t.Fatalf("获取空间邀请链接失败: %+v", err)
		}
		if len(resp.SpaceShareURL) < 8 {
			t.Errorf("空间邀请链接异常: %q", resp.SpaceShareURL)
		}
		t.Logf("空间邀请链接: %s", resp.SpaceShareURL)
	})

	t.Run("SpaceMembers", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}

		// 新增成员, auth=1 仅下载 (space_acl_add)
		if err := svc.AddSpaceMembers(ctx, &wedrive.SpaceACLAddRequest{
			SpaceID: env.spaceID,
			AuthInfo: []wedrive.AuthInfo{{
				Type:   1,
				UserID: userID,
				Auth:   1,
			}},
		}); err != nil {
			t.Fatalf("新增空间成员 %s 失败: %+v", userID, err)
		}

		// 校验成员已在空间中
		resp, err := svc.GetSpaceInfo(ctx, &wedrive.SpaceInfoRequest{SpaceID: env.spaceID})
		if err != nil {
			t.Fatalf("获取空间信息校验成员失败: %+v", err)
		}
		if !spaceHasMember(resp.SpaceInfo, userID) {
			t.Errorf("新增后空间成员中未找到 %s: %+v", userID, resp.SpaceInfo)
		}

		// 移除成员 (space_acl_del)
		if err := svc.RemoveSpaceMembers(ctx, &wedrive.SpaceACLDelRequest{
			SpaceID: env.spaceID,
			AuthInfo: []wedrive.AuthInfo{{
				Type:   1,
				UserID: userID,
			}},
		}); err != nil {
			t.Fatalf("移除空间成员 %s 失败: %+v", userID, err)
		}

		// 校验成员已被移除
		resp, err = svc.GetSpaceInfo(ctx, &wedrive.SpaceInfoRequest{SpaceID: env.spaceID})
		if err != nil {
			t.Fatalf("获取空间信息校验移除失败: %+v", err)
		}
		if spaceHasMember(resp.SpaceInfo, userID) {
			t.Errorf("移除后空间成员中仍存在 %s: %+v", userID, resp.SpaceInfo)
		}
	})

	// ==================== 文件生命周期 ====================

	t.Run("CreateFolderAndDoc", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		// file_type: 1:文件夹
		resp, err := svc.CreateFile(ctx, &wedrive.FileCreateRequest{
			SpaceID:  env.spaceID,
			FatherID: env.spaceID, // 根目录传 spaceid
			FileType: 1,
			FileName: folderName,
		})
		if err != nil {
			t.Fatalf("新建文件夹失败: %+v", err)
		}
		if resp.FileID == "" {
			t.Fatal("新建文件夹成功但 fileid 为空")
		}
		env.folderID = resp.FileID

		// file_type: 3:文档(在线文档), 在线文档才支持 file_secure_setting
		docResp, err := svc.CreateFile(ctx, &wedrive.FileCreateRequest{
			SpaceID:  env.spaceID,
			FatherID: env.spaceID,
			FileType: 3,
			FileName: docName,
		})
		if err != nil {
			t.Fatalf("新建在线文档失败: %+v", err)
		}
		if docResp.FileID == "" {
			t.Fatal("新建在线文档成功但 fileid 为空")
		}
		env.docID = docResp.FileID
		t.Logf("文件夹 fileid=%s, 在线文档 fileid=%s url=%s", env.folderID, env.docID, docResp.URL)
	})

	t.Run("UploadFile", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		resp, err := svc.UploadFile(ctx, &wedrive.FileUploadRequest{
			SpaceID:           env.spaceID,
			FatherID:          env.spaceID, // 根目录传 spaceid
			FileName:          fileName,
			FileBase64Content: base64.StdEncoding.EncodeToString(fileContent),
		})
		if err != nil {
			t.Fatalf("上传文件失败: %+v", err)
		}
		if resp.FileID == "" {
			t.Fatal("上传文件成功但 fileid 为空")
		}
		env.fileID = resp.FileID
		t.Logf("上传文件成功 fileid=%s size=%d", env.fileID, len(fileContent))
	})

	t.Run("ChunkUpload", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		// 单块文件 (≤2M): 累积 sha 即整个文件的 sha1
		chunkData := bytes.Repeat([]byte("wecom-core 分块上传测试数据 "), 20480) // 约 560KB
		sum := sha1.Sum(chunkData)
		initResp, err := svc.UploadInit(ctx, &wedrive.FileUploadInitRequest{
			SpaceID:      env.spaceID,
			FatherID:     env.spaceID,
			FileName:     chunkFileName,
			Size:         uint64(len(chunkData)),
			BlockSHA:     []string{hex.EncodeToString(sum[:])},
			SkipPushCard: true,
		})
		if err != nil {
			t.Fatalf("分块上传初始化失败: %+v", err)
		}
		if initResp.HitExist {
			// 命中秒传时上传流程已完成, 直接返回 fileid
			if initResp.FileID == "" {
				t.Fatal("命中秒传但未返回 fileid")
			}
			env.chunkID = initResp.FileID
			t.Logf("分块上传命中秒传 fileid=%s", env.chunkID)
			return
		}
		if initResp.UploadKey == "" {
			t.Fatal("未命中秒传但未返回 upload_key")
		}

		// 分块号 index 从 1 开始
		if _, err := svc.UploadPart(ctx, &wedrive.FileUploadPartRequest{
			UploadKey:         initResp.UploadKey,
			Index:             1,
			FileBase64Content: base64.StdEncoding.EncodeToString(chunkData),
		}); err != nil {
			t.Fatalf("分块上传失败: %+v", err)
		}

		finishResp, err := svc.UploadFinish(ctx, &wedrive.FileUploadFinishRequest{
			UploadKey: initResp.UploadKey,
		})
		if err != nil {
			t.Fatalf("分块上传完成失败: %+v", err)
		}
		if finishResp.FileID == "" {
			t.Fatal("分块上传完成但未返回 fileid")
		}
		env.chunkID = finishResp.FileID
		t.Logf("分块上传成功 fileid=%s size=%d", env.chunkID, len(chunkData))
	})

	t.Run("ListFiles", func(t *testing.T) {
		if env.spaceID == "" {
			t.Fatal("空间未创建")
		}
		// 根目录: 应包含 1 个文件夹 + 1 个在线文档 + 2 个文件
		resp, err := svc.ListFiles(ctx, &wedrive.FileListRequest{
			SpaceID:  env.spaceID,
			FatherID: env.spaceID,
			SortType: 1, // 名字升序
			Start:    0,
			Limit:    100,
		})
		if err != nil {
			t.Fatalf("获取根目录文件列表失败: %+v", err)
		}
		if resp.FileList == nil {
			t.Fatal("file_list 为空")
		}
		names := fileListNames(resp.FileList)
		for _, want := range []string{folderName, docName, fileName, chunkFileName} {
			if !containsString(names, want) {
				t.Errorf("根目录列表中未找到 %s, 实际: %v", want, names)
			}
		}
		t.Logf("根目录文件列表: %v (has_more=%v)", names, resp.HasMore)

		// 子目录: 移动前应为空
		if env.folderID == "" {
			t.Fatal("文件夹未创建")
		}
		subResp, err := svc.ListFiles(ctx, &wedrive.FileListRequest{
			SpaceID:  env.spaceID,
			FatherID: env.folderID,
			SortType: 1,
			Start:    0,
			Limit:    100,
		})
		if err != nil {
			t.Fatalf("获取子目录文件列表失败: %+v", err)
		}
		if len(fileListNames(subResp.FileList)) != 0 {
			t.Errorf("移动前子目录应为空, 实际: %v", fileListNames(subResp.FileList))
		}
	})

	t.Run("GetFileInfo", func(t *testing.T) {
		if env.fileID == "" {
			t.Fatal("文件未上传")
		}
		resp, err := svc.GetFileInfo(ctx, &wedrive.FileInfoRequest{FileID: env.fileID})
		if err != nil {
			t.Fatalf("获取文件信息失败: %+v", err)
		}
		if resp.FileInfo == nil {
			t.Fatal("file_info 为空")
		}
		if resp.FileInfo.FileName != fileName {
			t.Errorf("文件名不匹配: 期望 %s 实际 %s", fileName, resp.FileInfo.FileName)
		}
		if resp.FileInfo.FileSize != uint64(len(fileContent)) {
			t.Errorf("文件大小不匹配: 期望 %d 实际 %d", len(fileContent), resp.FileInfo.FileSize)
		}
		t.Logf("文件信息: %+v", resp.FileInfo)
	})

	t.Run("RenameFile", func(t *testing.T) {
		if env.fileID == "" {
			t.Fatal("文件未上传")
		}
		resp, err := svc.RenameFile(ctx, &wedrive.FileRenameRequest{
			FileID:  env.fileID,
			NewName: renamedFileName,
		})
		if err != nil {
			t.Fatalf("重命名文件失败: %+v", err)
		}
		// 部分环境下 file_rename 仅返回 errcode/errmsg, file 字段可能为空
		if resp.File != nil && resp.File.FileName != renamedFileName {
			t.Errorf("重命名后文件名不匹配: 期望 %s 实际 %s", renamedFileName, resp.File.FileName)
		}
	})

	t.Run("MoveFiles", func(t *testing.T) {
		if env.fileID == "" || env.folderID == "" {
			t.Fatal("文件或文件夹未就绪")
		}
		resp, err := svc.MoveFiles(ctx, &wedrive.FileMoveRequest{
			FatherID: env.folderID, // 移动到子目录
			FileID:   []string{env.fileID},
		})
		if err != nil {
			t.Fatalf("移动文件失败: %+v", err)
		}
		if len(resp.FileList.Item) == 0 {
			t.Error("移动文件成功但返回列表为空")
		}

		// 校验: 子目录中出现该文件, 根目录不再有
		subResp, err := svc.ListFiles(ctx, &wedrive.FileListRequest{
			SpaceID:  env.spaceID,
			FatherID: env.folderID,
			Start:    0,
			Limit:    100,
		})
		if err != nil {
			t.Fatalf("移动后获取子目录列表失败: %+v", err)
		}
		if !containsString(fileListNames(subResp.FileList), renamedFileName) {
			t.Errorf("移动后子目录中未找到 %s, 实际: %v", renamedFileName, fileListNames(subResp.FileList))
		}
		rootResp, err := svc.ListFiles(ctx, &wedrive.FileListRequest{
			SpaceID:  env.spaceID,
			FatherID: env.spaceID,
			Start:    0,
			Limit:    100,
		})
		if err != nil {
			t.Fatalf("移动后获取根目录列表失败: %+v", err)
		}
		if containsString(fileListNames(rootResp.FileList), renamedFileName) {
			t.Errorf("移动后根目录中仍存在 %s", renamedFileName)
		}
	})

	t.Run("ShareFile", func(t *testing.T) {
		if env.fileID == "" {
			t.Fatal("文件未上传")
		}
		resp, err := svc.ShareFile(ctx, &wedrive.FileShareRequest{FileID: env.fileID})
		if err != nil {
			t.Fatalf("获取文件分享链接失败: %+v", err)
		}
		if len(resp.ShareURL) < 8 {
			t.Errorf("文件分享链接异常: %q", resp.ShareURL)
		}
		t.Logf("文件分享链接: %s", resp.ShareURL)
	})

	t.Run("DownloadFile", func(t *testing.T) {
		if env.fileID == "" {
			t.Fatal("文件未上传")
		}
		// 仅普通文件支持下载, 文件夹与在线文档不支持
		resp, err := svc.DownloadFile(ctx, &wedrive.FileDownloadRequest{FileID: env.fileID})
		if err != nil {
			t.Fatalf("获取文件下载信息失败: %+v", err)
		}
		if len(resp.DownloadURL) < 8 {
			t.Errorf("下载链接异常: %q", resp.DownloadURL)
		}
		t.Logf("下载链接: %s (cookie_name=%s)", resp.DownloadURL, resp.CookieName)
	})

	// ==================== 文件权限 ====================

	t.Run("FileMembers", func(t *testing.T) {
		// 对普通文件: 接口可调用 (errcode=0), 但普通文件的 file_member_list 不回显,
		// 故仅验证调用成功
		if env.fileID != "" {
			if err := svc.AddFileMembers(ctx, &wedrive.FileACLAddRequest{
				FileID: env.fileID,
				AuthInfo: []wedrive.AuthInfo{{
					Type:   1,
					UserID: userID,
					Auth:   1,
				}},
			}); err != nil {
				t.Fatalf("普通文件新增文件成员 %s 失败: %+v", userID, err)
			}
			if err := svc.RemoveFileMembers(ctx, &wedrive.FileACLDelRequest{
				FileID: env.fileID,
				AuthInfo: []wedrive.AuthInfo{{
					Type:   1,
					UserID: userID,
				}},
			}); err != nil {
				t.Fatalf("普通文件移除文件成员 %s 失败: %+v", userID, err)
			}
		}

		// 对在线文档: file_member_list 会回显授权成员, 做完整的增删校验
		if env.docID == "" {
			t.Fatal("在线文档未创建")
		}
		// 新增文件成员, auth=1 仅下载(仅浏览)
		if err := svc.AddFileMembers(ctx, &wedrive.FileACLAddRequest{
			FileID: env.docID,
			AuthInfo: []wedrive.AuthInfo{{
				Type:   1,
				UserID: userID,
				Auth:   1,
			}},
		}); err != nil {
			t.Fatalf("新增文件成员 %s 失败: %+v", userID, err)
		}

		permResp, err := svc.GetFilePermission(ctx, &wedrive.GetFilePermissionRequest{FileID: env.docID})
		if err != nil {
			t.Fatalf("获取文件权限信息失败: %+v", err)
		}
		if !permHasMember(permResp, userID) {
			t.Errorf("新增后文件成员中未找到 %s: %+v", userID, permResp.FileMemberList)
		}
		t.Logf("文件权限: share_range=%+v secure_setting=%+v", permResp.ShareRange, permResp.SecureSetting)

		// 移除文件成员并校验
		if err := svc.RemoveFileMembers(ctx, &wedrive.FileACLDelRequest{
			FileID: env.docID,
			AuthInfo: []wedrive.AuthInfo{{
				Type:   1,
				UserID: userID,
			}},
		}); err != nil {
			t.Fatalf("移除文件成员 %s 失败: %+v", userID, err)
		}
		permResp, err = svc.GetFilePermission(ctx, &wedrive.GetFilePermissionRequest{FileID: env.docID})
		if err != nil {
			t.Fatalf("移除后获取文件权限信息失败: %+v", err)
		}
		if permHasMember(permResp, userID) {
			t.Errorf("移除后文件成员中仍存在 %s: %+v", userID, permResp.FileMemberList)
		}
	})

	t.Run("SetFileSetting", func(t *testing.T) {
		if env.fileID == "" {
			t.Fatal("文件未上传")
		}
		// auth_scope: 1:指定人 2:企业内 3:企业外; auth: 1:仅浏览(可下载)
		if err := svc.SetFileSetting(ctx, &wedrive.FileSettingRequest{
			FileID:    env.fileID,
			AuthScope: 2,
			Auth:      1,
		}); err != nil {
			t.Fatalf("修改文件分享设置失败: %+v", err)
		}
	})

	t.Run("SetFileSecureSetting", func(t *testing.T) {
		if env.docID == "" {
			t.Fatal("在线文档未创建")
		}
		// 仅在线文档支持水印设置, 对普通上传文件调用会报错;
		// 未开通微盘高级功能(专业版)的企业服务端会返回 -1 (提示 retry later),
		// 先重试一次, 仍失败视为环境能力限制而非 SDK 问题
		req := &wedrive.FileSecureSettingRequest{
			FileID: env.docID,
			Watermark: wedrive.WatermarkSetting{
				Text:       "wecom-core 集成测试",
				MarginType: 1, // 低密度水印
				ShowText:   true,
			},
		}
		var secureErr error
		for attempt := 1; attempt <= 2; attempt++ {
			if attempt > 1 {
				time.Sleep(2 * time.Second)
			}
			secureErr = svc.SetFileSecureSetting(ctx, req)
			if secureErr == nil {
				break
			}
		}
		if secureErr != nil {
			if ierrors.GetErrorCode(secureErr) == -1 {
				t.Skipf("在线文档水印设置不可用 (企业未开通微盘高级功能或服务暂不可用): %v", secureErr)
			}
			t.Fatalf("修改在线文档安全设置失败: %+v", secureErr)
		}
	})

	// ==================== 清理 ====================

	t.Run("DeleteFiles", func(t *testing.T) {
		if env.fileID == "" || env.chunkID == "" {
			t.Fatal("待删除文件未就绪")
		}
		// 一次删除两个文件; 文件夹与在线文档留给空间解散时清理
		if err := svc.DeleteFiles(ctx, &wedrive.FileDeleteRequest{
			FileID: []string{env.fileID, env.chunkID},
		}); err != nil {
			t.Fatalf("删除文件失败: %+v", err)
		}
	})
}

// spaceHasMember 判断空间成员列表中是否存在指定成员
func spaceHasMember(info *wedrive.SpaceInfo, userID string) bool {
	if info == nil || info.AuthList == nil {
		return false
	}
	for _, m := range info.AuthList.AuthInfo {
		if m.Type == 1 && m.UserID == userID {
			return true
		}
	}
	return false
}

// permHasMember 判断文件成员列表中是否存在指定成员
func permHasMember(resp *wedrive.GetFilePermissionResponse, userID string) bool {
	for _, m := range resp.FileMemberList {
		if m.Type == 1 && m.UserID == userID {
			return true
		}
	}
	return false
}

// fileListNames 提取文件列表中的文件名
func fileListNames(list *wedrive.FileInfoList) []string {
	if list == nil {
		return nil
	}
	names := make([]string, 0, len(list.Item))
	for _, f := range list.Item {
		names = append(names, f.FileName)
	}
	return names
}

// containsString 判断字符串切片中是否包含指定值
func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// TestWedriveChunkUpload 微盘多块分块上传集成测试, 真实调用企微接口:
// 生成 3 块 (>4M) 随机数据 → 计算分块累积 sha1 → UploadInit → UploadPart×3
// → UploadFinish → GetFileInfo 校验服务端大小 → DownloadFile 回读逐字节比对 → 删除清理。
// 单块 (<2M) 路径已在 TestWedriveLifecycle/ChunkUpload 覆盖;
// SDK 封装的本地路径上传见 TestWedriveUploadFileFromPath。
//
// 分块累积 sha1 规则 (官方 github.com/wecomopen/file_block_digest, 块大小固定 2M):
//   - 非最后一块: 对前 i 块依次 sha1_update, 取当前 SHA1 内部 state (h[0..4]),
//     按小端序输出 20 字节的 hex (40字符) —— 注意不是各分块单独的 sha1
//   - 最后一块: sha1_final, 即整个文件的 sha1
func TestWedriveChunkUpload(t *testing.T) {
	// 防回归: 固定样例的累积 sha1 必须与已验证实现的结果一致,
	// 直接覆盖生产实现 wedrive.CumulativeBlockSHA1 (已用官方 demo 文件向量验证)
	sample := append(
		bytes.Repeat([]byte("0123456789abcdef"), 131072),   // 2M
		bytes.Repeat([]byte("wecom-core-tail-"), 16384)..., // 256KB, 共 2 块
	)
	got, gotErr := wedriveSvc.CumulativeBlockSHA1(bytes.NewReader(sample), int64(len(sample)))
	if gotErr != nil {
		t.Fatalf("计算分块累积 sha1 失败: %+v", gotErr)
	}
	want := []string{
		"43cab5b0ca88f24cf46121ffb2047a347e79c225",
		"350d3252c55632306fde7578643e952ce900a63c",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("分块累积 sha1 实现与已验证结果不一致:\n got:  %v\n want: %v", got, want)
	}

	cli, err := wecom.Default()
	if err != nil {
		t.Fatalf("创建默认客户端失败: %+v", err)
	}

	ctx := context.Background()
	svc := cli.Wedrive

	// 建临时空间承接测试文件, 结束时解散
	tag := time.Now().Format("0102150405")
	spaceResp, err := svc.SpaceCreate(ctx, &wedrive.SpaceCreateRequest{
		SpaceName: "wecom-core分块上传测试-" + tag,
	})
	if err != nil {
		t.Fatalf("新建空间失败: %+v", err)
	}
	if spaceResp.SpaceID == "" {
		t.Fatal("新建空间成功但 spaceid 为空")
	}
	spaceID := spaceResp.SpaceID
	t.Cleanup(func() {
		if err := svc.DismissSpace(ctx, &wedrive.SpaceDismissRequest{SpaceID: spaceID}); err != nil {
			t.Errorf("清理: 解散测试空间 %s 失败: %+v", spaceID, err)
		}
	})

	// 3 块随机数据: 2M + 2M + 200KB; 头部写时间戳保证每轮内容唯一, 不会误判秒传
	totalSize := 2*wedriveSvc.UploadBlockSize + 200*1024
	data := make([]byte, totalSize)
	if _, err := rand.Read(data); err != nil {
		t.Fatalf("生成测试数据失败: %+v", err)
	}
	copy(data, fmt.Sprintf("wecom-core-it-%d", time.Now().UnixNano()))

	blockSHAs, shaErr := wedriveSvc.CumulativeBlockSHA1(bytes.NewReader(data), int64(len(data)))
	if shaErr != nil {
		t.Fatalf("计算分块累积 sha1 失败: %+v", shaErr)
	}
	blocks := wedriveSplitBlocks(data)
	t.Logf("测试数据: %d 字节, %d 块", totalSize, len(blocks))

	// 分块上传初始化
	fileName := "分块上传-" + tag + ".bin"
	initResp, err := svc.UploadInit(ctx, &wedrive.FileUploadInitRequest{
		SpaceID:      spaceID,
		FatherID:     spaceID, // 根目录传 spaceid
		FileName:     fileName,
		Size:         uint64(totalSize),
		BlockSHA:     blockSHAs,
		SkipPushCard: true,
	})
	if err != nil {
		t.Fatalf("分块上传初始化失败: %+v", err)
	}
	if initResp.HitExist {
		// 随机内容不应命中秒传, 防御性处理
		if initResp.FileID == "" {
			t.Fatal("命中秒传但未返回 fileid")
		}
		t.Logf("命中秒传 fileid=%s (跳过分块上传)", initResp.FileID)
		return
	}
	if initResp.UploadKey == "" {
		t.Fatal("未命中秒传但未返回 upload_key")
	}
	t.Logf("初始化成功 upload_key=%s", initResp.UploadKey)

	// 依次上传分块, 分块号 index 从 1 开始
	for i, block := range blocks {
		if _, err := svc.UploadPart(ctx, &wedrive.FileUploadPartRequest{
			UploadKey:         initResp.UploadKey,
			Index:             int32(i + 1),
			FileBase64Content: base64.StdEncoding.EncodeToString(block),
		}); err != nil {
			t.Fatalf("上传第 %d/%d 块失败: %+v", i+1, len(blocks), err)
		}
		t.Logf("第 %d/%d 块上传成功 (%d 字节)", i+1, len(blocks), len(block))
	}

	// 标记完成, 换取 fileid
	finishResp, err := svc.UploadFinish(ctx, &wedrive.FileUploadFinishRequest{
		UploadKey: initResp.UploadKey,
	})
	if err != nil {
		t.Fatalf("分块上传完成失败: %+v", err)
	}
	if finishResp.FileID == "" {
		t.Fatal("分块上传完成但未返回 fileid")
	}
	fileID := finishResp.FileID
	t.Logf("分块上传完成 fileid=%s", fileID)

	// 校验: 服务端文件大小与本地一致
	infoResp, err := svc.GetFileInfo(ctx, &wedrive.FileInfoRequest{FileID: fileID})
	if err != nil {
		t.Fatalf("获取上传文件信息失败: %+v", err)
	}
	if infoResp.FileInfo == nil {
		t.Fatal("file_info 为空")
	}
	if infoResp.FileInfo.FileSize != uint64(totalSize) {
		t.Errorf("服务端文件大小不匹配: 期望 %d 实际 %d", totalSize, infoResp.FileInfo.FileSize)
	}

	// 下载回读, 逐字节比对上传内容
	wedriveDownloadAndCompare(t, ctx, cli, fileID, data)

	// 清理测试文件
	if err := svc.DeleteFiles(ctx, &wedrive.FileDeleteRequest{FileID: []string{fileID}}); err != nil {
		t.Errorf("删除测试文件失败: %+v", err)
	}
}

// wedriveSplitBlocks 按微盘固定 2M 块大小切分数据
func wedriveSplitBlocks(data []byte) [][]byte {
	blocks := make([][]byte, 0, len(data)/wedriveSvc.UploadBlockSize+1)
	for start := 0; start < len(data); start += wedriveSvc.UploadBlockSize {
		end := min(start+wedriveSvc.UploadBlockSize, len(data))
		blocks = append(blocks, data[start:end])
	}
	return blocks
}

// wedriveDownloadAndCompare 下载指定文件并逐字节比对期望内容
func wedriveDownloadAndCompare(t *testing.T, ctx context.Context, cli *wecom.Client, fileID string, want []byte) {
	t.Helper()
	svc := cli.Wedrive
	dlResp, err := svc.DownloadFile(ctx, &wedrive.FileDownloadRequest{FileID: fileID})
	if err != nil {
		t.Fatalf("获取文件下载信息失败: %+v", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlResp.DownloadURL, nil)
	if err != nil {
		t.Fatalf("构造下载请求失败: %+v", err)
	}
	if dlResp.CookieName != "" {
		req.AddCookie(&http.Cookie{Name: dlResp.CookieName, Value: dlResp.CookieValue})
	}
	httpResp, err := (&http.Client{Timeout: 120 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("下载文件失败: %+v", err)
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK {
		t.Fatalf("下载文件状态码异常: %d", httpResp.StatusCode)
	}
	downloaded, err := io.ReadAll(httpResp.Body)
	if err != nil {
		t.Fatalf("读取下载内容失败: %+v", err)
	}
	if !bytes.Equal(downloaded, want) {
		t.Errorf("下载内容与上传内容不一致: 上传 %d 字节, 下载 %d 字节", len(want), len(downloaded))
	} else {
		t.Logf("下载回读逐字节比对一致 (%d 字节)", len(downloaded))
	}
}

// TestWedriveUploadFileFromPath 测试 Service.UploadFileFromPath 本地文件路径分块上传:
// 3 块随机文件真实上传 → 服务端大小校验 → 下载回读逐字节比对 → 相同内容二次上传命中秒传
// → 空文件/不存在文件应报错 → 删除清理。
func TestWedriveUploadFileFromPath(t *testing.T) {
	cli, err := wecom.Default()
	if err != nil {
		t.Fatalf("创建默认客户端失败: %+v", err)
	}

	ctx := context.Background()
	svc := cli.Wedrive

	// 建临时空间承接测试文件, 结束时解散
	tag := time.Now().Format("0102150405")
	spaceResp, err := svc.SpaceCreate(ctx, &wedrive.SpaceCreateRequest{
		SpaceName: "wecom-core本地分块上传测试-" + tag,
	})
	if err != nil {
		t.Fatalf("新建空间失败: %+v", err)
	}
	if spaceResp.SpaceID == "" {
		t.Fatal("新建空间成功但 spaceid 为空")
	}
	spaceID := spaceResp.SpaceID
	t.Cleanup(func() {
		if err := svc.DismissSpace(ctx, &wedrive.SpaceDismissRequest{SpaceID: spaceID}); err != nil {
			t.Errorf("清理: 解散测试空间 %s 失败: %+v", spaceID, err)
		}
	})

	// 3 块随机数据 (2M + 2M + 200KB) 写入本地临时文件; 头部时间戳保证每轮内容唯一
	totalSize := 2*wedriveSvc.UploadBlockSize + 200*1024
	data := make([]byte, totalSize)
	if _, err := rand.Read(data); err != nil {
		t.Fatalf("生成测试数据失败: %+v", err)
	}
	copy(data, fmt.Sprintf("wecom-core-it-%d", time.Now().UnixNano()))
	localPath := filepath.Join(t.TempDir(), "本地分块上传-"+tag+".bin")
	if err := os.WriteFile(localPath, data, 0o644); err != nil {
		t.Fatalf("写本地测试文件失败: %+v", err)
	}

	// 本地文件分块上传 (FatherID 留空默认上传到空间根目录)
	resp, err := svc.UploadFileFromPath(ctx, &wedrive.LocalFileUploadRequest{
		SpaceID:      spaceID,
		FilePath:     localPath,
		SkipPushCard: true,
	})
	if err != nil {
		t.Fatalf("本地文件分块上传失败: %+v", err)
	}
	if resp.FileID == "" {
		t.Fatal("上传成功但未返回 fileid")
	}
	fileID := resp.FileID
	t.Logf("本地文件分块上传成功 fileid=%s size=%d", fileID, totalSize)

	// 服务端文件大小校验
	infoResp, err := svc.GetFileInfo(ctx, &wedrive.FileInfoRequest{FileID: fileID})
	if err != nil {
		t.Fatalf("获取上传文件信息失败: %+v", err)
	}
	if infoResp.FileInfo == nil {
		t.Fatal("file_info 为空")
	}
	if infoResp.FileInfo.FileSize != uint64(totalSize) {
		t.Errorf("服务端文件大小不匹配: 期望 %d 实际 %d", totalSize, infoResp.FileInfo.FileSize)
	}

	// 下载回读, 逐字节比对
	wedriveDownloadAndCompare(t, ctx, cli, fileID, data)

	// 相同内容再次上传 (FileName 换名): 环境对内容级秒传的命中范围不一致
	// (有命中跨空间秒传的观察, 也有同空间换名未命中的观察), 故仅断言调用成功
	// 且返回 fileid, HitExist 分支的 fileid 返回已在 Lifecycle/ChunkUpload 真实验证
	resp2, err := svc.UploadFileFromPath(ctx, &wedrive.LocalFileUploadRequest{
		SpaceID:      spaceID,
		FilePath:     localPath,
		FileName:     "本地分块上传-秒传-" + tag + ".bin",
		SkipPushCard: true,
	})
	if err != nil {
		t.Fatalf("二次上传失败: %+v", err)
	}
	if resp2.FileID == "" {
		t.Fatal("二次上传成功但未返回 fileid")
	}
	if resp2.FileID == fileID {
		t.Logf("二次上传命中秒传 fileid=%s", resp2.FileID)
	} else {
		t.Logf("二次上传未命中秒传, 新文件 fileid=%s", resp2.FileID)
	}

	// 空文件与不存在的文件应返回错误
	emptyPath := filepath.Join(t.TempDir(), "empty.bin")
	if err := os.WriteFile(emptyPath, []byte{}, 0o644); err != nil {
		t.Fatalf("写空文件失败: %+v", err)
	}
	if _, err := svc.UploadFileFromPath(ctx, &wedrive.LocalFileUploadRequest{
		SpaceID:  spaceID,
		FilePath: emptyPath,
	}); err == nil {
		t.Error("空文件上传应返回错误")
	}
	if _, err := svc.UploadFileFromPath(ctx, &wedrive.LocalFileUploadRequest{
		SpaceID:  spaceID,
		FilePath: filepath.Join(t.TempDir(), "no-such-file.bin"),
	}); err == nil {
		t.Error("不存在的文件上传应返回错误")
	} else {
		t.Logf("不存在文件正确报错: %v", err)
	}

	// 清理测试文件
	if err := svc.DeleteFiles(ctx, &wedrive.FileDeleteRequest{FileID: []string{fileID}}); err != nil {
		t.Errorf("删除测试文件失败: %+v", err)
	}
}
