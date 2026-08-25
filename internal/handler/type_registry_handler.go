package handler

import (
	"net/http"

	"codecservice/internal/model"
	"codecservice/pkg/httpx"
)

func (s *Server) registerTypeRegistryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/type-registries", s.createTypeRegistry)
	mux.HandleFunc("GET /api/type-registries", s.listTypeRegistry)
	mux.HandleFunc("GET /api/type-registries/{id}", s.getTypeRegistry)
	mux.HandleFunc("DELETE /api/type-registries/{id}", s.deleteTypeRegistry)
}

type createTypeRegistryRequest struct {
	CodecID  string `json:"codec_id"`
	TypeName string `json:"type_name"`
	Format   string `json:"format"`
	SchemaID string `json:"schema_id"`
}

func (s *Server) createTypeRegistry(w http.ResponseWriter, r *http.Request) {
	var req createTypeRegistryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateTypeRegistry(model.TypeRegistry{CodecID: req.CodecID, TypeName: req.TypeName, Format: req.Format, SchemaID: req.SchemaID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listTypeRegistry(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TypeRegistryFilter{
		CodecID:  r.URL.Query().Get("codec_id"),
		TypeName: r.URL.Query().Get("type_name"),
	}
	items, total, err := s.svc.ListTypeRegistries(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTypeRegistry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetTypeRegistry(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteTypeRegistry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteTypeRegistry(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
