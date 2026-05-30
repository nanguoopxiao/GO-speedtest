package storage

import "context"

// EnsureSchema 创建测速结果表和常用索引；重复执行是安全的。
func (s *Store) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, schemaSQL)
	return err
}

// schemaSQL 保持启动即初始化的轻量部署方式，适合当前单表存储模型。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS speedtest_results (
    id BIGSERIAL PRIMARY KEY,
    public_id TEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    client_ip TEXT NOT NULL,
    ispinfo JSONB,
    extra JSONB,
    user_agent TEXT NOT NULL DEFAULT '',
    accept_language TEXT NOT NULL DEFAULT '',
    download_mbps DOUBLE PRECISION NOT NULL CHECK (download_mbps >= 0 AND download_mbps <= 3000),
    upload_mbps DOUBLE PRECISION NOT NULL CHECK (upload_mbps >= 0 AND upload_mbps <= 3000),
    ping_ms DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (ping_ms >= 0),
    jitter_ms DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (jitter_ms >= 0),
    telemetry_log TEXT NOT NULL DEFAULT '',
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_speedtest_results_created_at
    ON speedtest_results (created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_speedtest_results_download
    ON speedtest_results (download_mbps DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_speedtest_results_upload
    ON speedtest_results (upload_mbps DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_speedtest_results_client_ip
    ON speedtest_results (client_ip)
    WHERE deleted_at IS NULL;
`
