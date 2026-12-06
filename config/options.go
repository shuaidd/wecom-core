package config

import (
	"fmt"
	"time"

	"github.com/shuaidd/wecom-core/internal/client"
	"github.com/shuaidd/wecom-core/pkg/cache"
	"github.com/shuaidd/wecom-core/pkg/interceptor"
	"github.com/shuaidd/wecom-core/pkg/logger"
)

// Option 配置选项函数
type Option func(*Config)

// WithCorpID 设置企业ID
func WithCorpID(corpID string) Option {
	return func(c *Config) {
		c.CorpID = corpID
	}
}

// WithAgent 添加单个应用配置
func WithAgent(agentName string, agentID int64, secret string, agentDesc string) Option {
	return func(c *Config) {
		agent := &AgentConfig{
			AgentID:   agentID,
			Secret:    secret,
			AgentName: agentName,
			AgentDesc: agentDesc,
		}

		registerAgent(c, agent)
	}
}

func WithAgentAndAesToken(agentName string, agentID int64, secret string, agentDesc string, token string, encodingAESKey string) Option {
	return func(c *Config) {
		agent := &AgentConfig{
			AgentID:        agentID,
			Secret:         secret,
			AgentName:      agentName,
			AgentDesc:      agentDesc,
			Token:          token,
			EncodingAESKey: encodingAESKey,
		}

		registerAgent(c, agent)
	}
}

func registerAgent(c *Config, agent *AgentConfig) {
	if c.Agents == nil {
		c.Agents = make(map[string]*AgentConfig)
	}

	// 同时注册名称和ID两个key，便于按名称或ID查找
	primaryKey := ""
	if agent.AgentName != "" {
		c.Agents[agent.AgentName] = agent
		primaryKey = agent.AgentName
	}
	if agent.AgentID > 0 {
		idKey := fmt.Sprintf("%d", agent.AgentID)
		c.Agents[idKey] = agent
		if primaryKey == "" {
			primaryKey = idKey
		}
	}

	// 第一个注册的应用作为默认应用（未指定应用上下文时使用）
	if c.defaultAgentKey == "" && primaryKey != "" {
		c.defaultAgentKey = primaryKey
	}
}

// WithAgents 批量添加应用配置
func WithAgents(agents ...*AgentConfig) Option {
	return func(c *Config) {
		for _, agent := range agents {
			registerAgent(c, agent)
		}
	}
}

// WithBaseURL 设置API基础URL
func WithBaseURL(baseURL string) Option {
	return func(c *Config) {
		c.BaseURL = baseURL
	}
}

// WithTimeout 设置HTTP请求超时时间
func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

// WithRetry 设置最大重试次数
func WithRetry(maxRetries int) Option {
	return func(c *Config) {
		c.MaxRetries = maxRetries
	}
}

// WithBackoff 设置退避时间
func WithBackoff(initial, max time.Duration) Option {
	return func(c *Config) {
		c.InitialBackoff = initial
		c.MaxBackoff = max
	}
}

// WithLogger 设置日志记录器
func WithLogger(logger logger.Logger) Option {
	return func(c *Config) {
		c.Logger = logger
	}
}

// WithCache 设置缓存
func WithCache(cache cache.Cache) Option {
	return func(c *Config) {
		c.Cache = cache
	}
}

// WithDebug 设置debug模式
func WithDebug(debug bool) Option {
	return func(c *Config) {
		c.Debug = debug
	}
}

// WithRequestInterceptor 添加请求拦截器
func WithRequestInterceptor(interceptors ...interceptor.RequestInterceptor) Option {
	return func(c *Config) {
		c.RequestInterceptors = append(c.RequestInterceptors, interceptors...)
	}
}

// WithResponseInterceptor 添加响应拦截器（解析前）
func WithResponseInterceptor(interceptors ...interceptor.ResponseInterceptor) Option {
	return func(c *Config) {
		c.ResponseInterceptors = append(c.ResponseInterceptors, interceptors...)
	}
}

// WithAfterResponseInterceptor 添加响应后拦截器（解析后）
func WithAfterResponseInterceptor(interceptors ...interceptor.AfterResponseInterceptor) Option {
	return func(c *Config) {
		c.AfterResponseInterceptors = append(c.AfterResponseInterceptors, interceptors...)
	}
}

func WithDecoder(decoder client.Decoder) Option {
	return func(c *Config) {
		c.Decoder = decoder
	}
}

func WithToken(with bool) Option {
	return func(c *Config) {
		c.WithToken = with
	}
}
