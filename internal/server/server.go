package server

import (
	"html/template"
	"net/http"
	"time"

	"speedtest/internal/config"
	"speedtest/internal/storage"
	"speedtest/internal/web"
)

// Server 保存 HTTP 层运行所需的配置、存储和模板资源。
type Server struct {
	cfg       config.Config
	store     *storage.Store
	templates *template.Template
	staticFS  http.FileSystem
}

// New 创建完整的 HTTP 路由树。store 可以为 nil，此时结果保存相关接口会返回 503。
func New(cfg config.Config, store *storage.Store) (http.Handler, error) {
	templates, err := web.Templates()
	if err != nil {
		return nil, err
	}
	server := &Server{
		cfg:       cfg,
		store:     store,
		templates: templates,
		staticFS:  http.FS(web.StaticFS()),
	}

	mux := http.NewServeMux()
	staticHandler := http.FileServer(server.staticFS)
	mux.Handle("GET /static/", http.StripPrefix("/static/", staticHandler))
	mux.Handle("GET /speedtest.js", staticHandler)
	mux.Handle("GET /speedtest_worker.js", staticHandler)
	mux.Handle("GET /favicon.ico", staticHandler)

	mux.HandleFunc("GET /", server.handleIndex)
	mux.HandleFunc("GET /healthz", server.handleHealth)
	mux.HandleFunc("GET /result/{id}", server.handleResultPage)
	mux.HandleFunc("GET /admin", server.handleAdmin)

	mux.HandleFunc("GET /api/v1/ip", server.handleIP)
	mux.HandleFunc("GET /api/v1/download", server.handleDownload)
	mux.HandleFunc("GET /api/v1/ping", server.handlePing)
	mux.HandleFunc("POST /api/v1/upload", server.handleUpload)
	mux.HandleFunc("POST /api/v1/results", server.handleCreateResult)
	mux.HandleFunc("GET /api/v1/results/{id}", server.handleResultJSON)
	mux.HandleFunc("GET /api/v1/results", server.handleResultsList)

	return server.middleware(mux), nil
}

// middleware 统一设置禁用缓存、安全响应头和按需 CORS 头。
func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		if r.Method == http.MethodOptions {
			setCORS(w)
			noStore(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Query().Has("cors") || r.Header.Get("Origin") != "" {
			setCORS(w)
		}
		noStore(w)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
		_ = started
	})
}

// setCORS 保持与 LibreSpeed 前端兼容，允许跨域测速请求。
func setCORS(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Content-Encoding, Content-Type")
}

// noStore 避免测速数据、结果接口和静态入口被浏览器或代理缓存。
func noStore(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0, s-maxage=0")
	h.Add("Cache-Control", "post-check=0, pre-check=0")
	h.Set("Pragma", "no-cache")
}

// handleHealth 提供给反向代理、systemd 或监控系统的轻量健康检查。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}
