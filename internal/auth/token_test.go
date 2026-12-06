package auth

import (
	"testing"

	"github.com/shuaidd/wecom-core/pkg/logger"
)

func TestGetAgentSecretWithDefault(t *testing.T) {
	tm := NewTokenManager("corp1", "https://example.com", nil, logger.NewNoopLogger())

	// 模拟 wecom.New 的注册方式：同一应用以名称和ID两个key注册
	tm.RegisterAgent("app1", "corp1", 1000001, "secret1")
	tm.RegisterAgent("1000001", "corp1", 1000001, "secret1")

	// 未设置默认应用时，空 key 无法解析（多应用场景必须显式指定）
	if got := tm.getAgentSecret(""); got != "" {
		t.Fatalf("expected empty secret before default is set, got %q", got)
	}

	tm.SetDefaultAgent("app1")

	if got := tm.getAgentSecret(""); got != "secret1" {
		t.Fatalf("expected secret1 via default agent, got %q", got)
	}
	if got := tm.getAgentSecret("1000001"); got != "secret1" {
		t.Fatalf("expected secret1 by id key, got %q", got)
	}
	if got := tm.getAgentSecret("missing"); got != "" {
		t.Fatalf("expected empty for unknown agent, got %q", got)
	}
}

func TestGetAgentSecretSingleAgentFallback(t *testing.T) {
	tm := NewTokenManager("corp1", "https://example.com", nil, logger.NewNoopLogger())
	tm.RegisterAgent("only", "corp1", 1, "s-only")

	// 兼容：未设置默认应用且只注册了一个应用时，直接使用该应用
	if got := tm.getAgentSecret(""); got != "s-only" {
		t.Fatalf("expected single agent fallback, got %q", got)
	}
}
