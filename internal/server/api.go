package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"speedtest/internal/model"
)

// ipResponse 保持 LibreSpeed getIP 接口期望的字段名。
type ipResponse struct {
	ProcessedString string `json:"processedString"`
	RawISPInfo      any    `json:"rawIspInfo"`
}

// handleIP 返回客户端地址；只有请求 isp=true 且地址不是内网地址时才查询外部 ISP 信息。
func (s *Server) handleIP(w http.ResponseWriter, r *http.Request) {
	clientIP := s.clientIP(r)
	info := localIPInfo(clientIP)
	if info != "" || !r.URL.Query().Has("isp") {
		writeJSON(w, ipResponse{ProcessedString: joinIPInfo(clientIP, info), RawISPInfo: ""})
		return
	}

	raw, isp := s.fetchISPInfo(r.Context(), clientIP)
	writeJSON(w, ipResponse{ProcessedString: joinIPInfo(clientIP, isp), RawISPInfo: raw})
}

// handleDownload 持续输出随机数据，浏览器通过 XHR 进度事件计算下载速度。
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	chunks := parseBoundedInt(r.URL.Query().Get("ckSize"), 100, 1, s.cfg.MaxDownloadMB)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=random.dat")
	w.Header().Set("Content-Transfer-Encoding", "binary")
	w.Header().Set("Content-Length", strconv.Itoa(chunks*1024*1024))

	block := make([]byte, 1024*1024)
	if _, err := rand.Read(block); err != nil {
		http.Error(w, "random source unavailable", http.StatusInternalServerError)
		return
	}
	flusher, _ := w.(http.Flusher)
	for i := 0; i < chunks; i++ {
		if _, err := w.Write(block); err != nil {
			return
		}
		if flusher != nil {
			flusher.Flush()
		}
		select {
		case <-r.Context().Done():
			return
		default:
		}
	}
}

// handlePing 返回空响应，前端用请求往返时间估算延迟和抖动。
func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Length", "0")
	w.WriteHeader(http.StatusOK)
}

// handleUpload 读取并丢弃上传体，前端通过上传进度事件计算上传速度。
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	maxBytes := int64(s.cfg.MaxUploadMB) * 1024 * 1024
	body := http.MaxBytesReader(w, r.Body, maxBytes)
	defer body.Close()
	if _, err := io.Copy(io.Discard, body); err != nil {
		http.Error(w, "upload too large or interrupted", http.StatusRequestEntityTooLarge)
		return
	}
	w.Header().Set("Content-Length", "0")
	w.WriteHeader(http.StatusOK)
}

// handleCreateResult 接收前端遥测表单，校验指标后写入 PostgreSQL。
func (s *Server) handleCreateResult(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "result storage is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := parseForm(r); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	download, err := parseRequiredMetric(r.FormValue("dl"), 3000)
	if err != nil {
		http.Error(w, "invalid download metric", http.StatusBadRequest)
		return
	}
	upload, err := parseRequiredMetric(r.FormValue("ul"), 3000)
	if err != nil {
		http.Error(w, "invalid upload metric", http.StatusBadRequest)
		return
	}
	ping := parseOptionalMetric(r.FormValue("ping"))
	jitter := parseOptionalMetric(r.FormValue("jitter"))
	clientIP := s.clientIP(r)
	if s.cfg.RedactIP {
		clientIP = "0.0.0.0"
	}
	ispInfo := normalizeJSON(redactText(r.FormValue("ispinfo"), s.cfg.RedactIP))
	extra := normalizeJSON(redactText(r.FormValue("extra"), s.cfg.RedactIP))

	result, err := s.store.InsertResult(r.Context(), model.CreateResult{
		ClientIP:       clientIP,
		ISPInfoJSON:    ispInfo,
		ExtraJSON:      extra,
		UserAgent:      r.UserAgent(),
		AcceptLanguage: r.Header.Get("Accept-Language"),
		DownloadMbps:   download,
		UploadMbps:     upload,
		PingMs:         ping,
		JitterMs:       jitter,
		TelemetryLog:   redactText(r.FormValue("log"), s.cfg.RedactIP),
	})
	if err != nil {
		http.Error(w, "store result", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "id %s", result.PublicID)
}

// handleResultJSON 返回单条测速结果的 JSON 表示，便于分享页或外部系统读取。
func (s *Server) handleResultJSON(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "result storage is not configured", http.StatusServiceUnavailable)
		return
	}
	result, err := s.store.GetResult(r.Context(), r.PathValue("id"))
	if err != nil {
		http.Error(w, "load result", http.StatusInternalServerError)
		return
	}
	if result == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, resultJSON(*result))
}

// handleResultsList 返回最近测速结果，首页侧栏会用它刷新近期记录。
func (s *Server) handleResultsList(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "result storage is not configured", http.StatusServiceUnavailable)
		return
	}
	latest, err := s.store.Latest(r.Context(), parseBoundedInt(r.URL.Query().Get("limit"), 20, 1, 100))
	if err != nil {
		http.Error(w, "load results", http.StatusInternalServerError)
		return
	}
	rows := make([]map[string]any, 0, len(latest))
	for _, result := range latest {
		rows = append(rows, resultJSON(result))
	}
	writeJSON(w, rows)
}

// resultJSON 只暴露公开结果页需要的字段，避免把诊断日志等内部数据带到 API。
func resultJSON(result model.Result) map[string]any {
	return map[string]any{
		"id":        result.PublicID,
		"timestamp": result.CreatedAt.Format(time.RFC3339),
		"download":  result.DownloadMbps,
		"upload":    result.UploadMbps,
		"ping":      result.PingMs,
		"jitter":    result.JitterMs,
		"clientIp":  result.ClientIP,
	}
}

// clientIP 在明确启用 TrustProxy 时读取代理头，否则只信任 RemoteAddr。
func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			part := strings.TrimSpace(strings.Split(forwarded, ",")[0])
			if net.ParseIP(strings.TrimPrefix(part, "::ffff:")) != nil {
				return strings.TrimPrefix(part, "::ffff:")
			}
		}
		if realIP := r.Header.Get("X-Real-IP"); net.ParseIP(strings.TrimPrefix(realIP, "::ffff:")) != nil {
			return strings.TrimPrefix(realIP, "::ffff:")
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	host = strings.TrimPrefix(host, "::ffff:")
	if net.ParseIP(host) == nil {
		return "0.0.0.0"
	}
	return host
}

// fetchISPInfo 通过 ipinfo.io 查询公网地址的运营商信息，失败时返回可展示的 Unknown ISP。
func (s *Server) fetchISPInfo(ctx context.Context, ip string) (map[string]any, string) {
	requestURL := "https://ipinfo.io/" + ip + "/json"
	if s.cfg.IPInfoToken != "" {
		requestURL += "?token=" + s.cfg.IPInfoToken
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return map[string]any{}, "Unknown ISP"
	}
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]any{}, "Unknown ISP"
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return map[string]any{}, "Unknown ISP"
	}
	var raw map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&raw); err != nil {
		return map[string]any{}, "Unknown ISP"
	}
	org, _ := raw["org"].(string)
	org = strings.TrimSpace(org)
	if org == "" {
		org = "Unknown ISP"
	}
	if strings.HasPrefix(org, "AS") {
		parts := strings.SplitN(org, " ", 2)
		if len(parts) == 2 {
			org = parts[1]
		}
	}
	if country, _ := raw["country"].(string); country != "" {
		org += ", " + country
	}
	return raw, org
}

// localIPInfo 为本机、内网和链路本地地址生成本地说明，避免无意义地查询外部 ISP 服务。
func localIPInfo(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "Unknown IP"
	}
	if parsed.IsLoopback() {
		return "localhost access"
	}
	if parsed.IsPrivate() {
		return "private network access"
	}
	if parsed.IsLinkLocalUnicast() {
		return "link-local access"
	}
	return ""
}

// joinIPInfo 拼出 LibreSpeed 前端展示的客户端地址字符串。
func joinIPInfo(ip, info string) string {
	if strings.TrimSpace(info) == "" {
		return ip
	}
	return ip + " - " + info
}

// parseForm 同时兼容现代浏览器的 multipart/form-data 和老环境的 urlencoded 表单。
func parseForm(r *http.Request) error {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil && !errors.Is(err, http.ErrMissingBoundary) {
			return err
		}
	}
	return r.ParseForm()
}

// parseRequiredMetric 校验必须存在的测速指标，并限制异常值写入数据库。
func parseRequiredMetric(value string, max float64) (float64, error) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 || parsed > max {
		return 0, errors.New("invalid metric")
	}
	return parsed, nil
}

// parseOptionalMetric 对可选指标采用宽松策略，缺失或非法时记录为 0。
func parseOptionalMetric(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 {
		return 0
	}
	return parsed
}

// parseBoundedInt 解析 URL 查询参数，并把结果夹在允许范围内。
func parseBoundedInt(value string, fallback, minValue, maxValue int) int {
	if maxValue < minValue {
		maxValue = minValue
	}
	if fallback < minValue {
		fallback = minValue
	}
	if fallback > maxValue {
		fallback = maxValue
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	if parsed < minValue {
		return minValue
	}
	if parsed > maxValue {
		return maxValue
	}
	return parsed
}

// normalizeJSON 保留合法 JSON；普通字符串会被编码成 JSON 字符串后再入库。
func normalizeJSON(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if json.Valid([]byte(trimmed)) {
		return trimmed
	}
	encoded, err := json.Marshal(trimmed)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// redactText 在隐私模式下对文本中的 IP 字面量做尽力脱敏。
func redactText(value string, redact bool) string {
	if !redact {
		return value
	}
	return ipLiteral.ReplaceAllString(value, "0.0.0.0")
}

// ipLiteral 覆盖常见 IPv4 和未完全压缩的 IPv6 字面量，主要用于遥测日志脱敏。
var ipLiteral = regexp.MustCompile(`(?i)(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)|(?:[0-9a-f]{1,4}:){2,7}[0-9a-f]{0,4}`)

// writeJSON 统一 JSON 响应头和编码行为。
func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}
