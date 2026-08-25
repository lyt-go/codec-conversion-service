package handler

import (
	"net/http"

	"codecservice/internal/model"
	"codecservice/pkg/httpx"
)

func (s *Server) registerBatchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/batches", s.createBatch)
	mux.HandleFunc("GET /api/batches", s.listBatch)
	mux.HandleFunc("GET /api/batches/{id}", s.getBatch)
	mux.HandleFunc("PUT /api/batches/{id}", s.updateBatch)
	mux.HandleFunc("DELETE /api/batches/{id}", s.deleteBatch)
	mux.HandleFunc("PATCH /api/batches/{id}/status", s.transitionBatch)
}

type createBatchRequest struct {
	Name       string `json:"name"`
	CodecID    string `json:"codec_id"`
	TotalCount int    `json:"total_count"`
	DoneCount  int    `json:"done_count"`
}

func (s *Server) createBatch(w http.ResponseWriter, r *http.Request) {
	var req createBatchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateBatch(model.Batch{Name: req.Name, CodecID: req.CodecID, TotalCount: req.TotalCount, DoneCount: req.DoneCount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listBatch(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BatchFilter{
		CodecID: r.URL.Query().Get("codec_id"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListBatches(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetBatch(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateBatchRequest struct {
	Name       string `json:"name"`
	CodecID    string `json:"codec_id"`
	TotalCount int    `json:"total_count"`
	DoneCount  int    `json:"done_count"`
}

func (s *Server) updateBatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateBatchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateBatch(id, model.Batch{Name: req.Name, CodecID: req.CodecID, TotalCount: req.TotalCount, DoneCount: req.DoneCount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteBatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteBatch(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionBatchRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionBatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionBatchRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionBatch(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
