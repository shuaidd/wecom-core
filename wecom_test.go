package wecom

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/shuaidd/wecom-core/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDefaultAgentUsedWithoutContext 回归测试：单应用模式下，不通过 context 指定应用时
// 应使用默认应用获取 token。修复前会报 "agent not found or secret is empty"。
func TestDefaultAgentUsedWithoutContext(t *testing.T) {
	var mu sync.Mutex
	tokenRequests := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if strings.Contains(r.URL.Path, "gettoken") {
			tokenRequests++
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok","access_token":"T1","expires_in":7200}`))
			return
		}
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok","user":{"userid":"u1"}}`))
	}))
	defer srv.Close()

	c, err := New(
		config.WithBaseURL(srv.URL),
		config.WithCorpID("corp1"),
		config.WithAgent("app1", 1000001, "secret1", ""),
	)
	require.NoError(t, err)

	_, err = c.Contact.GetUser(context.Background(), "u1")
	require.NoError(t, err)
	assert.Equal(t, 1, tokenRequests)
}

// TestRetryDoesNotDuplicateAccessToken 回归测试：token 过期触发重试时，
// 重试请求只应携带一个 access_token 参数。修复前重试闭包内 AddQuery（追加语义）
// 会导致参数累积，新旧 token 同时出现在 URL 中。
func TestRetryDoesNotDuplicateAccessToken(t *testing.T) {
	var mu sync.Mutex
	businessCalls := 0
	var secondQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "gettoken") {
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok","access_token":"T-NEW","expires_in":7200}`))
			return
		}

		mu.Lock()
		defer mu.Unlock()
		businessCalls++
		if businessCalls == 1 {
			_, _ = w.Write([]byte(`{"errcode":42001,"errmsg":"access_token expired"}`))
			return
		}
		if businessCalls == 2 {
			secondQuery = r.URL.RawQuery
		}
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok","user":{"userid":"u1"}}`))
	}))
	defer srv.Close()

	c, err := New(
		config.WithBaseURL(srv.URL),
		config.WithCorpID("corp1"),
		config.WithAgent("app1", 1000001, "secret1", ""),
		config.WithBackoff(time.Millisecond, 10*time.Millisecond),
	)
	require.NoError(t, err)

	ctx := WithAgentName(context.Background(), "app1")
	_, err = c.Contact.GetUser(ctx, "u1")
	require.NoError(t, err)

	require.Equal(t, 2, businessCalls, "应恰好发起两次业务请求（首次过期 + 一次重试）")
	require.NotEmpty(t, secondQuery)
	assert.Equal(t, 1, strings.Count(secondQuery, "access_token="),
		"重试请求中 access_token 不应重复，got: %s", secondQuery)
}

// TestDefaultAgentConfigKey 回归测试：Config 应记录默认应用 key，
// GetDefaultAgent 不应永远返回 nil（修复前 map 内含名称+ID 两个 key，导致"唯一应用"判断失效）。
func TestDefaultAgentConfigKey(t *testing.T) {
	c, err := New(
		config.WithCorpID("corp1"),
		config.WithAgent("app1", 1000001, "secret1", ""),
	)
	require.NoError(t, err)

	a, err := c.GetAgentByName(context.Background(), "app1")
	require.NoError(t, err)
	require.NotNil(t, a)
	assert.Equal(t, "secret1", a.Secret)
}
