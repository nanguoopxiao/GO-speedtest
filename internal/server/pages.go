package server

import (
	"crypto/subtle"
	"net/http"
	"time"

	"speedtest/internal/model"
)

// indexPageData 是首页模板需要的展示数据。
type indexPageData struct {
	PublicName string
	PublicOrg  string
	HasStorage bool
}

// resultPageData 是单次测速结果页的主体数据和榜单数据。
type resultPageData struct {
	PublicName string
	Result     *model.Result
	Rank       model.RankSummary
	Latest     []model.Result
	TopWeek    []model.Result
	TopAll     []model.Result
}

// adminPageData 是管理后台的近期结果和排行榜数据。
type adminPageData struct {
	PublicName string
	Latest     []model.Result
	TopWeek    []model.Result
	TopAll     []model.Result
}

// handleIndex 渲染测速首页，非根路径交给 404 处理。
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data := indexPageData{PublicName: s.cfg.PublicName, PublicOrg: s.cfg.PublicOrg, HasStorage: s.store != nil}
	s.render(w, "index.html", data)
}

// handleResultPage 渲染可分享的结果页，并附带近期结果和下载排行。
func (s *Server) handleResultPage(w http.ResponseWriter, r *http.Request) {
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

	latest, _ := s.store.Latest(r.Context(), 20)
	since := time.Now().AddDate(0, 0, -7)
	topWeek, _ := s.store.TopDownload(r.Context(), &since, 20)
	topAll, _ := s.store.TopDownload(r.Context(), nil, 20)
	rank, _ := s.store.RankSummary(r.Context(), *result)

	s.render(w, "result.html", resultPageData{
		PublicName: s.cfg.PublicName,
		Result:     result,
		Rank:       rank,
		Latest:     latest,
		TopWeek:    topWeek,
		TopAll:     topAll,
	})
}

// handleAdmin 渲染 Basic Auth 保护的管理后台。
func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "result storage is not configured", http.StatusServiceUnavailable)
		return
	}
	if s.cfg.AdminPassword == "" {
		http.Error(w, "admin password is not configured", http.StatusServiceUnavailable)
		return
	}
	_, password, ok := r.BasicAuth()
	if !ok || subtle.ConstantTimeCompare([]byte(password), []byte(s.cfg.AdminPassword)) != 1 {
		w.Header().Set("WWW-Authenticate", `Basic realm="speedtest admin"`)
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	latest, err := s.store.Latest(r.Context(), 100)
	if err != nil {
		http.Error(w, "load latest", http.StatusInternalServerError)
		return
	}
	since := time.Now().AddDate(0, 0, -7)
	topWeek, _ := s.store.TopDownload(r.Context(), &since, 20)
	topAll, _ := s.store.TopDownload(r.Context(), nil, 20)
	s.render(w, "admin.html", adminPageData{PublicName: s.cfg.PublicName, Latest: latest, TopWeek: topWeek, TopAll: topAll})
}

// render 执行嵌入的 Go template，并统一设置 HTML 响应类型。
func (s *Server) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "render template", http.StatusInternalServerError)
	}
}
