package handler

import (
	"net/http"
	"strconv"

	"geolocation/internal/model"
	"geolocation/pkg/httpx"
)

func (s *Server) registerCoordinateRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/coordinates", s.createCoordinate)
	mux.HandleFunc("GET /api/coordinates", s.listCoordinates)
	mux.HandleFunc("GET /api/coordinates/nearest", s.nearestCoordinates)
	mux.HandleFunc("GET /api/coordinates/by-place/{placeID}", s.listCoordinatesByPlace)
	mux.HandleFunc("GET /api/coordinates/{id}", s.getCoordinate)
	mux.HandleFunc("PUT /api/coordinates/{id}", s.updateCoordinate)
	mux.HandleFunc("DELETE /api/coordinates/{id}", s.deleteCoordinate)
}

type createCoordinateRequest struct {
	Label     string  `json:"label"`
	PlaceID   string  `json:"place_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (s *Server) createCoordinate(w http.ResponseWriter, r *http.Request) {
	var req createCoordinateRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCoordinate(model.Coordinate{
		Label:     req.Label,
		PlaceID:   req.PlaceID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCoordinates(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListCoordinates())
}

func (s *Server) listCoordinatesByPlace(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListCoordinatesByPlace(r.PathValue("placeID")))
}

func (s *Server) getCoordinate(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCoordinate(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) updateCoordinate(w http.ResponseWriter, r *http.Request) {
	var req createCoordinateRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCoordinate(r.PathValue("id"), model.Coordinate{
		Label:     req.Label,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCoordinate(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCoordinate(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) nearestCoordinates(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	httpx.OK(w, s.svc.NearestCoordinates(lat, lng, n))
}
