package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtdata-provider/internal/store"
)

// Config 是服务配置：JSON 文件（可选，经 CONFIG_PATH 指定）+ 环境变量覆盖。
type Config struct {
	Server ServerConfig `json:"server"`
	Store  store.Config `json:"store"`
	Log    LogConfig    `json:"log"`
}

type ServerConfig struct {
	Addr string `json:"addr"`
	// APIBaseURL API 网关基址，派生身份云上游：<base>/qtcloud-auth。
	APIBaseURL string `json:"api_base_url"`
	// APIToken 机器接口令牌（验证结论写入、台账读取）；为空不鉴权。
	APIToken string `json:"api_token"`
}

type LogConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

// Load 读取配置：默认值 → JSON 文件（path 非空时）→ 环境变量逐项覆盖。
// 环境变量优先读 QTDATA_ 前缀，其次无前缀旧名。
func Load(path string) (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Addr:       ":8000",
			APIBaseURL: "https://api.quanttide.com",
		},
		Store: store.Config{
			Driver:   "file",
			Path:     "data",
			Endpoint: "oss-cn-hangzhou.aliyuncs.com",
		},
		Log: LogConfig{Level: "info", Format: "text"},
	}

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config: %w", err)
		}
	}

	cfg.Server.Addr = env("QTDATA_ADDR", "ADDR", cfg.Server.Addr)
	cfg.Server.APIBaseURL = env("QTDATA_API_BASE_URL", "API_BASE_URL", cfg.Server.APIBaseURL)
	cfg.Server.APIToken = env("QTDATA_API_TOKEN", "API_TOKEN", cfg.Server.APIToken)
	cfg.Store.Driver = env("QTDATA_STORE_DRIVER", "STORE_DRIVER", cfg.Store.Driver)
	cfg.Store.Path = env("QTDATA_STORE_PATH", "STORE_PATH", cfg.Store.Path)
	cfg.Store.Endpoint = env("QTDATA_OSS_ENDPOINT", "OSS_ENDPOINT", cfg.Store.Endpoint)
	cfg.Store.AccessKeyID = env("QTDATA_OSS_ACCESS_KEY_ID", "OSS_ACCESS_KEY_ID", cfg.Store.AccessKeyID)
	cfg.Store.AccessKeySecret = env("QTDATA_OSS_ACCESS_KEY_SECRET", "OSS_ACCESS_KEY_SECRET", cfg.Store.AccessKeySecret)
	cfg.Log.Level = env("QTDATA_LOG_LEVEL", "LOG_LEVEL", cfg.Log.Level)
	cfg.Log.Format = env("QTDATA_LOG_FORMAT", "LOG_FORMAT", cfg.Log.Format)

	return cfg, nil
}

// env 依次读取前缀名与旧名，均未设置时返回默认值。
func env(key, legacyKey, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if v := os.Getenv(legacyKey); v != "" {
		return v
	}
	return def
}

// AuthBase 身份云基址（qtcloud-auth）。写入者一律回查身份云，客户端不传用户 id。
func (c *Config) AuthBase() string {
	return identity.AuthBaseURL(c.Server.APIBaseURL)
}
