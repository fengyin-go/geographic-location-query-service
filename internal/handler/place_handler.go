package handler

import (
	"net/http"
	"strconv"
	"strings"

	"geolocation/internal/model"
	"geolocation/pkg/httpx"
)

func (s *Server) registerPlaceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/places", s.createPlace)
	mux.HandleFunc("GET /api/places", s.listPlaces)
	mux.HandleFunc("GET /api/places/nearest", s.nearestPlaces)
	mux.HandleFunc("GET /api/places/within", s.placesWithin)
	mux.HandleFunc("GET /api/places/distance-matrix", s.distanceMatrix)
	mux.HandleFunc("GET /api/places/{id}", s.getPlace)
	mux.HandleFunc("GET /api/places/{id}/detail", s.getPlaceDetail)
	mux.HandleFunc("PUT /api/places/{id}", s.updatePlace)
	mux.HandleFunc("DELETE /api/places/{id}", s.deletePlace)
}

type createPlaceRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

func (s *Server) createPlace(w http.ResponseWriter, r *http.Request) {
	var req createPlaceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePlace(model.Place{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPlaces(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PlaceFilter{
		Category: r.URL.Query().Get("category"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPlaces(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPlace(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPlace(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updatePlace(w http.ResponseWriter, r *http.Request) {
	var req createPlaceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePlace(r.PathValue("id"), model.Place{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePlace(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePlace(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) nearestPlaces(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	httpx.OK(w, s.svc.NearestPlaces(lat, lng, n))
}

func (s *Server) placesWithin(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	radius, _ := strconv.ParseFloat(r.URL.Query().Get("radius"), 64)
	httpx.OK(w, s.svc.PlacesWithinRadius(lat, lng, radius))
}

func (s *Server) getPlaceDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.svc.GetPlaceDetail(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, detail)
}

func (s *Server) distanceMatrix(w http.ResponseWriter, r *http.Request) {
	ids := strings.Split(r.URL.Query().Get("ids"), ",")
	httpx.OK(w, s.svc.DistanceMatrix(ids))
}
