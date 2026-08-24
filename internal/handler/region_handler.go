package handler

import (
	"net/http"
	"strconv"

	"geolocation/internal/model"
	"geolocation/pkg/httpx"
)

func (s *Server) registerRegionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/regions", s.createRegion)
	mux.HandleFunc("GET /api/regions", s.listRegions)
	mux.HandleFunc("GET /api/regions/tree", s.regionTree)
	mux.HandleFunc("GET /api/regions/{id}", s.getRegion)
	mux.HandleFunc("GET /api/regions/{id}/descendants", s.regionDescendants)
	mux.HandleFunc("PUT /api/regions/{id}", s.updateRegion)
	mux.HandleFunc("DELETE /api/regions/{id}", s.deleteRegion)
}

type createRegionRequest struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	ParentID string `json:"parent_id"`
	Level    int    `json:"level"`
}

func (s *Server) createRegion(w http.ResponseWriter, r *http.Request) {
	var req createRegionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	reg, err := s.svc.CreateRegion(model.Region{
		Name:     req.Name,
		Code:     req.Code,
		ParentID: req.ParentID,
		Level:    req.Level,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, reg)
}

func (s *Server) listRegions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	level, _ := strconv.Atoi(r.URL.Query().Get("level"))
	filter := model.RegionFilter{
		ParentID: r.URL.Query().Get("parent_id"),
		Level:    level,
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListRegions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) regionTree(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.RegionTree())
}

func (s *Server) getRegion(w http.ResponseWriter, r *http.Request) {
	reg, err := s.svc.GetRegion(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, reg)
}

func (s *Server) regionDescendants(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.Descendants(r.PathValue("id")))
}

func (s *Server) updateRegion(w http.ResponseWriter, r *http.Request) {
	var req createRegionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	reg, err := s.svc.UpdateRegion(r.PathValue("id"), model.Region{
		Name:  req.Name,
		Code:  req.Code,
		Level: req.Level,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, reg)
}

func (s *Server) deleteRegion(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRegion(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
