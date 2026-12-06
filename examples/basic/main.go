package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/shuaidd/wecom-core"
	"github.com/shuaidd/wecom-core/config"
	"github.com/shuaidd/wecom-core/pkg/logger"
)

func main() {
	// 凭证从环境变量读取，避免硬编码泄露：
	//   export WECOM_CORP_ID="wwXXXXXX"
	//   export WECOM_AGENT_NAME="app"
	//   export WECOM_AGENT_ID="1000001"
	//   export WECOM_AGENT_SECRET="XXXXXX"
	corpID := os.Getenv("WECOM_CORP_ID")
	agentName := os.Getenv("WECOM_AGENT_NAME")
	agentID, err := strconv.ParseInt(os.Getenv("WECOM_AGENT_ID"), 10, 64)
	if err != nil {
		log.Fatalf("请设置 WECOM_AGENT_ID 环境变量: %v", err)
	}
	secret := os.Getenv("WECOM_AGENT_SECRET")

	// 创建企业微信客户端（第一个注册的应用即为默认应用，
	// 不通过 wecom.WithAgentName/WithAgentID 指定时会使用它）
	client, err := wecom.New(
		config.WithCorpID(corpID),
		config.WithAgent(agentName, agentID, secret, "示例应用"),
		config.WithLogger(logger.NewStdLogger()),
	)
	if err != nil {
		log.Fatalf("Failed to create wecom client: %v", err)
	}

	ctx := wecom.WithTraceID(context.Background(), "demo-trace-id")

	// 读取成员信息
	userID := os.Getenv("WECOM_DEMO_USERID")
	if userID == "" {
		userID = "userID"
	}
	user, err := client.Contact.GetUser(ctx, userID)
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}

	fmt.Printf("成员信息: UserID=%s, Name=%s, Mobile=%s\n",
		user.UserID, user.Name, user.Mobile)
}
