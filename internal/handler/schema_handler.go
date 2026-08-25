package handler

import (
	"net/http"

	"codecservice/internal/model"
	"codecservice/pkg/httpx"
)

func (s *Server) registerSchemaRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/schemas", s.createSchema)
	mux.HandleFunc("GET /api/schemas", s.listSchema)
	mux.HandleFunc("GET /api/schemas/{id}", s.getSchema)
	mux.HandleFunc("PUT /api/schemas/{id}", s.updateSchema)
	mux.HandleFunc("DELETE /api/schemas/{id}", s.deleteSchema)
	mux.HandleFunc("PATCH /api/schemas/{id}/status", s.transitionSchema)
}

type createSchemaRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Version     string `json:"version"`
}

func (s *Server) createSchema(w http.ResponseWriter, r *http.Request) {
	var req createSchemaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateSchema(model.Schema{Name: req.Name, Description: req.Description, Content: req.Content, Version: req.Version})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listSchema(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SchemaFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListSchemas(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSchema(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetSchema(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateSchemaRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Version     string `json:"version"`
}

func (s *Server) updateSchema(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateSchemaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateSchema(id, model.Schema{Name: req.Name, Description: req.Description, Content: req.Content, Version: req.Version})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteSchema(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSchema(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionSchemaRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionSchema(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionSchemaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionSchema(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
