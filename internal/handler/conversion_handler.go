package handler

import (
	"net/http"

	"codecservice/internal/model"
	"codecservice/pkg/httpx"
)

func (s *Server) registerConversionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/conversions", s.createConversion)
	mux.HandleFunc("GET /api/conversions", s.listConversion)
	mux.HandleFunc("GET /api/conversions/{id}", s.getConversion)
	mux.HandleFunc("DELETE /api/conversions/{id}", s.deleteConversion)
}

type createConversionRequest struct {
	CodecID    string `json:"codec_id"`
	SourceType string `json:"source_type"`
	TargetType string `json:"target_type"`
	InputSize  int    `json:"input_size"`
	OutputSize int    `json:"output_size"`
	Status     string `json:"status"`
}

func (s *Server) createConversion(w http.ResponseWriter, r *http.Request) {
	var req createConversionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateConversion(model.Conversion{
		CodecID:    req.CodecID,
		SourceType: req.SourceType,
		TargetType: req.TargetType,
		InputSize:  req.InputSize,
		OutputSize: req.OutputSize,
		Status:     req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listConversion(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConversionFilter{
		CodecID: r.URL.Query().Get("codec_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListConversions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConversion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetConversion(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteConversion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteConversion(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
