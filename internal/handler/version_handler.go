package handler

import (
	"net/http"

	"codecservice/internal/model"
	"codecservice/pkg/httpx"
)

func (s *Server) registerVersionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/versions", s.createVersion)
	mux.HandleFunc("GET /api/versions", s.listVersion)
	mux.HandleFunc("GET /api/versions/{id}", s.getVersion)
	mux.HandleFunc("DELETE /api/versions/{id}", s.deleteVersion)
}

type createVersionRequest struct {
	CodecID   string `json:"codec_id"`
	Version   string `json:"version"`
	Changelog string `json:"changelog"`
}

func (s *Server) createVersion(w http.ResponseWriter, r *http.Request) {
	var req createVersionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateVersion(model.Version{CodecID: req.CodecID, Version: req.Version, Changelog: req.Changelog})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listVersion(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.VersionFilter{
		CodecID: r.URL.Query().Get("codec_id"),
	}
	items, total, err := s.svc.ListVersions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetVersion(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteVersion(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
