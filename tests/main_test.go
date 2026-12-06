package tests

import (
	"fmt"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

// TestMain 集成测试入口。这些测试需要真实的企微凭证与网络,
// 只有设置 WECOM_INTEGRATION=1 时才会执行, 否则整包跳过,
// 保证 go test ./... 在无凭证环境(CI/本地)不会被污染。
// 注意: TestMain 必须位于 _test.go 文件中才会被测试框架识别。
func TestMain(m *testing.M) {
	if os.Getenv("WECOM_INTEGRATION") != "1" {
		fmt.Println("跳过集成测试: 需要真实凭证, 请设置 WECOM_INTEGRATION=1 并配置 .env")
		os.Exit(0)
	}

	godotenv.Load()
	proxy := os.Getenv("proxy") == "true"
	if proxy {
		initByProxy()
	} else {
		initByDirect()
	}

	m.Run()
}
