package config

import (
	"net"
	"net/url"
	"os"
	"strconv"
	"time"
)

const defaultAddr = ":8090"

// Config 是服务运行时配置，所有字段都从环境变量或默认值组装而来。
type Config struct {
	// Addr 是 HTTP 服务监听地址，例如 :8090 或 0.0.0.0:8090。
	Addr string
	// DatabaseURL 为空时禁用结果保存和排行榜能力。
	DatabaseURL string
	// PublicName 和 PublicOrg 用于页面展示。
	PublicName string
	PublicOrg  string
	// AdminPassword 为空时管理后台不可用。
	AdminPassword string
	// RedactIP 开启后会在新结果和日志中隐藏客户端 IP。
	RedactIP bool
	// TrustProxy 开启后才会信任 X-Forwarded-For 和 X-Real-IP。
	TrustProxy bool
	// IPInfoToken 用于可选的 ipinfo.io ISP 查询。
	IPInfoToken string
	// MaxDownloadMB 和 MaxUploadMB 限制单次测速请求体量。
	MaxDownloadMB int
	MaxUploadMB   int
	// ReadTimeout 和 WriteTimeout 传给 net/http Server。
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Load 从环境变量加载配置，并为未设置的选项填入安全的本地默认值。
func Load() Config {
	return Config{
		Addr:          envString("SPEEDTEST_ADDR", defaultAddr),
		DatabaseURL:   databaseURLFromEnv(),
		PublicName:    envString("SPEEDTEST_PUBLIC_NAME", "网络测速"),
		PublicOrg:     envString("SPEEDTEST_PUBLIC_ORG", ""),
		AdminPassword: envString("SPEEDTEST_ADMIN_PASSWORD", ""),
		RedactIP:      envBool("SPEEDTEST_REDACT_IP", false),
		TrustProxy:    envBool("SPEEDTEST_TRUST_PROXY", false),
		IPInfoToken:   envString("SPEEDTEST_IPINFO_TOKEN", ""),
		MaxDownloadMB: envInt("SPEEDTEST_MAX_DOWNLOAD_MB", 1024),
		MaxUploadMB:   envInt("SPEEDTEST_MAX_UPLOAD_MB", 2048),
		ReadTimeout:   time.Duration(envInt("SPEEDTEST_READ_TIMEOUT_SECONDS", 0)) * time.Second,
		WriteTimeout:  time.Duration(envInt("SPEEDTEST_WRITE_TIMEOUT_SECONDS", 0)) * time.Second,
	}
}

// databaseURLFromEnv 优先使用完整连接串，其次由拆分的数据库变量拼出 PostgreSQL URL。
func databaseURLFromEnv() string {
	if value := envString("SPEEDTEST_DATABASE_URL", ""); value != "" {
		return value
	}
	if value := envString("DATABASE_URL", ""); value != "" {
		return value
	}

	host := envString("SPEEDTEST_DB_HOST", "")
	if host == "" {
		return ""
	}
	port := envString("SPEEDTEST_DB_PORT", "5432")
	username := envString("SPEEDTEST_DB_USER", "")
	password := envString("SPEEDTEST_DB_PASSWORD", "")
	database := envString("SPEEDTEST_DB_NAME", "")
	sslMode := envString("SPEEDTEST_DB_SSLMODE", "disable")
	if username == "" || database == "" {
		return ""
	}

	dbURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(username, password),
		Host:   net.JoinHostPort(host, port),
		Path:   database,
	}
	query := dbURL.Query()
	query.Set("sslmode", sslMode)
	dbURL.RawQuery = query.Encode()
	return dbURL.String()
}

// envString 读取字符串环境变量，空字符串会回退到 fallback。
func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// envInt 读取整数环境变量，解析失败时保持 fallback，避免启动被非关键配置阻断。
func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

// envBool 读取布尔环境变量，支持 strconv.ParseBool 接受的常见写法。
func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
