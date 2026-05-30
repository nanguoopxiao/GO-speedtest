package model

import "time"

// Result 是数据库中一条完整的测速记录。
type Result struct {
	ID             int64
	PublicID       string
	CreatedAt      time.Time
	ClientIP       string
	ISPInfoJSON    string
	ExtraJSON      string
	UserAgent      string
	AcceptLanguage string
	DownloadMbps   float64
	UploadMbps     float64
	PingMs         float64
	JitterMs       float64
	TelemetryLog   string
}

// CreateResult 是创建测速记录时由 HTTP 层传入的字段集合。
type CreateResult struct {
	ClientIP       string
	ISPInfoJSON    string
	ExtraJSON      string
	UserAgent      string
	AcceptLanguage string
	DownloadMbps   float64
	UploadMbps     float64
	PingMs         float64
	JitterMs       float64
	TelemetryLog   string
}

// RankSummary 表示当前结果在所有未删除结果中的相对位置。
type RankSummary struct {
	Total        int64
	DownloadRank int64
	UploadRank   int64
}
