package wedrive

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"

	"github.com/shuaidd/wecom-core/types/wedrive"
)

// UploadBlockSize 微盘分块上传固定分块大小: 2M (2097152字节), 官方规定不可调整
const UploadBlockSize = 2 * 1024 * 1024

// uploadFileSizeLimit 分块上传文件大小上限: 20G
const uploadFileSizeLimit = 20 << 30

// UploadFileFromPath 从本地文件路径分块上传文件到微盘 (单文件最大 20G)。
//
// 内部自动完成整个分块上传流程:
//  1. 按固定 2M 分块计算分块累积 sha1 (block_sha), 流式读取, 内存占用与文件大小无关
//  2. file_upload_init 初始化, 命中秒传时直接返回已有文件的 fileid
//  3. file_upload_part 逐块上传 (分块号 index 从 1 开始)
//  4. file_upload_finish 完成上传, 返回新建文件的 fileid
//
// FatherID 为空时默认上传到空间根目录 (根目录的 fatherid 传 spaceid)。
// FileName 为空时取文件路径的基名。分块按顺序串行上传, 官方文档建议
// 并发数不超过 10, 如有性能需求可基于 UploadInit/UploadPart/UploadFinish 自行并发。
func (s *Service) UploadFileFromPath(ctx context.Context, req *wedrive.LocalFileUploadRequest) (*wedrive.FileUploadFinishResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("wedrive: request is nil")
	}
	if req.FilePath == "" {
		return nil, fmt.Errorf("wedrive: file path is empty")
	}
	if req.SpaceID == "" {
		return nil, fmt.Errorf("wedrive: spaceid is empty")
	}

	f, err := os.Open(req.FilePath)
	if err != nil {
		return nil, fmt.Errorf("wedrive: open file: %w", err)
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("wedrive: stat file: %w", err)
	}
	size := fi.Size()
	if size <= 0 {
		return nil, fmt.Errorf("wedrive: file is empty: %s", req.FilePath)
	}
	if size > uploadFileSizeLimit {
		return nil, fmt.Errorf("wedrive: file size %d exceeds chunk upload limit %d", size, uploadFileSizeLimit)
	}

	fileName := req.FileName
	if fileName == "" {
		fileName = filepath.Base(req.FilePath)
	}
	fatherID := req.FatherID
	if fatherID == "" {
		fatherID = req.SpaceID // 根目录的 fatherid 传 spaceid
	}

	// 第一遍读取: 流式计算分块累积 sha1
	blockSHAs, err := CumulativeBlockSHA1(f, size)
	if err != nil {
		return nil, fmt.Errorf("wedrive: compute block sha1: %w", err)
	}

	initResp, err := s.UploadInit(ctx, &wedrive.FileUploadInitRequest{
		SpaceID:      req.SpaceID,
		FatherID:     fatherID,
		FileName:     fileName,
		Size:         uint64(size),
		BlockSHA:     blockSHAs,
		SkipPushCard: req.SkipPushCard,
	})
	if err != nil {
		return nil, err
	}
	// 命中秒传: 上传流程已完成, 直接返回已存在文件的 fileid
	if initResp.HitExist {
		return &wedrive.FileUploadFinishResponse{
			Response: initResp.Response,
			FileID:   initResp.FileID,
		}, nil
	}
	if initResp.UploadKey == "" {
		return nil, fmt.Errorf("wedrive: upload_init ok but upload_key is empty")
	}

	// 第二遍读取: 逐块上传, 分块号 index 从 1 开始
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("wedrive: seek file: %w", err)
	}
	buf := make([]byte, UploadBlockSize)
	for index := int32(1); ; index++ {
		n, rerr := io.ReadFull(f, buf)
		if n == 0 {
			break
		}
		if _, err := s.UploadPart(ctx, &wedrive.FileUploadPartRequest{
			UploadKey:         initResp.UploadKey,
			Index:             index,
			FileBase64Content: base64.StdEncoding.EncodeToString(buf[:n]),
		}); err != nil {
			return nil, fmt.Errorf("wedrive: upload part %d: %w", index, err)
		}
		if rerr != nil {
			break // 最后一块 (可能不足 2M)
		}
	}

	return s.UploadFinish(ctx, &wedrive.FileUploadFinishRequest{UploadKey: initResp.UploadKey})
}

// CumulativeBlockSHA1 计算微盘分块上传所需的 block_sha 列表, 从 r 流式读取 size 字节。
//
// 分块累积 sha1 规则 (官方 github.com/wecomopen/file_block_digest, 分块固定 2M):
//   - 非最后一块: 对前 i 块依次 sha1_update, 取当前 SHA1 内部 state (h[0..4]),
//     按小端序输出的 20 字节 hex —— 注意不是各分块单独的 sha1
//   - 最后一块: sha1_final, 即整个文件的 sha1
//
// 实现已用官方 demo 文件 (sha_calc_demo.txt, 5999998字节, 3块) 的期望值验证一致。
func CumulativeBlockSHA1(r io.Reader, size int64) ([]string, error) {
	if size <= 0 {
		return nil, fmt.Errorf("wedrive: invalid size %d", size)
	}
	shas := make([]string, 0, size/UploadBlockSize+1)
	st := &blockSHA1State{h: [5]uint32{0x67452301, 0xEFCDAB89, 0x98BADCFE, 0x10325476, 0xC3D2E1F0}}
	full := sha1.New()
	buf := make([]byte, UploadBlockSize)
	var read int64
	for read < size {
		n, rerr := io.ReadFull(r, buf)
		read += int64(n)
		if n > 0 {
			chunk := buf[:n]
			full.Write(chunk)
			if read == size { // 最后一块: 整个文件的 sha1
				shas = append(shas, hex.EncodeToString(full.Sum(nil)))
				break
			}
			st.write(chunk)
			shas = append(shas, st.hexState())
		}
		if rerr != nil {
			return nil, fmt.Errorf("wedrive: read data: %w (read %d/%d)", rerr, read, size)
		}
	}
	return shas, nil
}

// blockSHA1State 仅用于计算分块累积 sha1 的 SHA1 内部 state, 不做 padding/finalization。
type blockSHA1State struct {
	h [5]uint32
}

func (s *blockSHA1State) write(p []byte) {
	// 累积 sha 只在整块边界取 state, 输入应总是 64 字节的倍数 (2M 整块), 尾部零头忽略
	for len(p) >= 64 {
		s.process(p[:64])
		p = p[64:]
	}
}

func (s *blockSHA1State) process(block []byte) {
	var w [80]uint32
	for i := 0; i < 16; i++ {
		w[i] = binary.BigEndian.Uint32(block[i*4:])
	}
	for i := 16; i < 80; i++ {
		w[i] = bits.RotateLeft32(w[i-3]^w[i-8]^w[i-14]^w[i-16], 1)
	}
	a, b, c, d, e := s.h[0], s.h[1], s.h[2], s.h[3], s.h[4]
	for i := 0; i < 80; i++ {
		var f, k uint32
		switch {
		case i < 20:
			f = (b & c) | (^b & d)
			k = 0x5A827999
		case i < 40:
			f = b ^ c ^ d
			k = 0x6ED9EBA1
		case i < 60:
			f = (b & c) | (b & d) | (c & d)
			k = 0x8F1BBCDC
		default:
			f = b ^ c ^ d
			k = 0xCA62C1D6
		}
		tmp := bits.RotateLeft32(a, 5) + f + e + k + w[i]
		e = d
		d = c
		c = bits.RotateLeft32(b, 30)
		b = a
		a = tmp
	}
	s.h[0] += a
	s.h[1] += b
	s.h[2] += c
	s.h[3] += d
	s.h[4] += e
}

// hexState 按小端序输出 h[0..4] 的 20 字节 hex
func (s *blockSHA1State) hexState() string {
	buf := make([]byte, 0, 20)
	for _, v := range s.h {
		buf = append(buf, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
	}
	return hex.EncodeToString(buf)
}
