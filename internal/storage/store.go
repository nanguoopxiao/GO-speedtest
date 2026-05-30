package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"speedtest/internal/model"
)

// Store 封装 PostgreSQL 连接池和测速结果查询。
type Store struct {
	pool *pgxpool.Pool
}

// Open 建立 PostgreSQL 连接池，确认连接可用，并自动初始化表结构。
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 16
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	store := &Store{pool: pool}
	if err := store.pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	if err := store.EnsureSchema(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return store, nil
}

// Close 关闭底层连接池。允许对 nil Store 调用，方便上层 defer。
func (s *Store) Close() {
	if s != nil && s.pool != nil {
		s.pool.Close()
	}
}

// InsertResult 写入一次测速结果，并在极低概率 public_id 冲突时自动重试。
func (s *Store) InsertResult(ctx context.Context, input model.CreateResult) (*model.Result, error) {
	if s == nil {
		return nil, errors.New("storage is not configured")
	}
	var result model.Result
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		publicID, err := newPublicID()
		if err != nil {
			return nil, err
		}
		row := s.pool.QueryRow(ctx, `
            INSERT INTO speedtest_results (
                public_id, client_ip, ispinfo, extra, user_agent, accept_language,
                download_mbps, upload_mbps, ping_ms, jitter_ms, telemetry_log
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
            RETURNING id, public_id, created_at, client_ip, COALESCE(ispinfo::text, ''),
                COALESCE(extra::text, ''), user_agent, accept_language, download_mbps,
                upload_mbps, ping_ms, jitter_ms, telemetry_log
        `,
			publicID,
			input.ClientIP,
			jsonArg(input.ISPInfoJSON),
			jsonArg(input.ExtraJSON),
			input.UserAgent,
			input.AcceptLanguage,
			input.DownloadMbps,
			input.UploadMbps,
			input.PingMs,
			input.JitterMs,
			input.TelemetryLog,
		)
		if err := scanResult(row, &result); err != nil {
			lastErr = err
			if strings.Contains(err.Error(), "speedtest_results_public_id_key") {
				continue
			}
			return nil, err
		}
		return &result, nil
	}
	return nil, fmt.Errorf("generate unique public id: %w", lastErr)
}

// GetResult 按公开 ID 读取单条未删除的测速结果。
func (s *Store) GetResult(ctx context.Context, publicID string) (*model.Result, error) {
	if s == nil {
		return nil, errors.New("storage is not configured")
	}
	var result model.Result
	row := s.pool.QueryRow(ctx, `
        SELECT id, public_id, created_at, client_ip, COALESCE(ispinfo::text, ''),
            COALESCE(extra::text, ''), user_agent, accept_language, download_mbps,
            upload_mbps, ping_ms, jitter_ms, telemetry_log
        FROM speedtest_results
        WHERE public_id = $1 AND deleted_at IS NULL
    `, publicID)
	if err := scanResult(row, &result); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

// Latest 返回最近的测速结果，limit 超出范围时回退到默认值。
func (s *Store) Latest(ctx context.Context, limit int) ([]model.Result, error) {
	if s == nil {
		return nil, errors.New("storage is not configured")
	}
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
        SELECT id, public_id, created_at, client_ip, COALESCE(ispinfo::text, ''),
            COALESCE(extra::text, ''), user_agent, accept_language, download_mbps,
            upload_mbps, ping_ms, jitter_ms, telemetry_log
        FROM speedtest_results
        WHERE deleted_at IS NULL
        ORDER BY created_at DESC
        LIMIT $1
    `, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanResults(rows)
}

// TopDownload 返回按下载速度排序的结果；since 非空时只统计指定时间之后的数据。
func (s *Store) TopDownload(ctx context.Context, since *time.Time, limit int) ([]model.Result, error) {
	if s == nil {
		return nil, errors.New("storage is not configured")
	}
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	query := `
        SELECT id, public_id, created_at, client_ip, COALESCE(ispinfo::text, ''),
            COALESCE(extra::text, ''), user_agent, accept_language, download_mbps,
            upload_mbps, ping_ms, jitter_ms, telemetry_log
        FROM speedtest_results
        WHERE deleted_at IS NULL`
	args := []any{}
	if since != nil {
		args = append(args, *since)
		query += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY download_mbps DESC, created_at DESC LIMIT $%d", len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanResults(rows)
}

// RankSummary 计算当前结果在下载和上传维度超过了多少历史结果。
func (s *Store) RankSummary(ctx context.Context, result model.Result) (model.RankSummary, error) {
	if s == nil {
		return model.RankSummary{}, errors.New("storage is not configured")
	}
	var summary model.RankSummary
	err := s.pool.QueryRow(ctx, `
        SELECT COUNT(*),
            COUNT(*) FILTER (WHERE download_mbps <= $1),
            COUNT(*) FILTER (WHERE upload_mbps <= $2)
        FROM speedtest_results
        WHERE deleted_at IS NULL
    `, result.DownloadMbps, result.UploadMbps).Scan(&summary.Total, &summary.DownloadRank, &summary.UploadRank)
	return summary, err
}

// scanResults 将 pgx.Rows 批量转换为业务模型。
func scanResults(rows pgx.Rows) ([]model.Result, error) {
	results := make([]model.Result, 0)
	for rows.Next() {
		var result model.Result
		if err := scanResult(rows, &result); err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// resultScanner 抽象 QueryRow 和 Rows 的共同 Scan 行为，复用单行扫描逻辑。
type resultScanner interface {
	Scan(dest ...any) error
}

// scanResult 按 SELECT 字段顺序填充 Result。
func scanResult(row resultScanner, result *model.Result) error {
	return row.Scan(
		&result.ID,
		&result.PublicID,
		&result.CreatedAt,
		&result.ClientIP,
		&result.ISPInfoJSON,
		&result.ExtraJSON,
		&result.UserAgent,
		&result.AcceptLanguage,
		&result.DownloadMbps,
		&result.UploadMbps,
		&result.PingMs,
		&result.JitterMs,
		&result.TelemetryLog,
	)
}

// jsonArg 把空 JSON 字段转为 SQL NULL，非空内容交给 PostgreSQL JSONB 校验。
func jsonArg(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

// newPublicID 生成适合 URL 展示的短 ID，并避开容易混淆的字符。
func newPublicID() (string, error) {
	const alphabet = "23456789abcdefghijkmnpqrstuvwxyz"
	bytes := make([]byte, 12)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	out := make([]byte, 12)
	for i, b := range bytes {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}
