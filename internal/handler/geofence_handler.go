package handler

import (
	"net/http"
	"strconv"

	"geolocation/internal/model"
	"geolocation/pkg/httpx"
)

func (s *Server) registerGeofenceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/geofences", s.createGeofence)
	mux.HandleFunc("GET /api/geofences", s.listGeofences)
	mux.HandleFunc("GET /api/geofences/check", s.checkPoint)
	mux.HandleFunc("GET /api/geofences/{id}", s.getGeofence)
	mux.HandleFunc("PUT /api/geofences/{id}", s.updateGeofence)
	mux.HandleFunc("DELETE /api/geofences/{id}", s.deleteGeofence)
}

type createGeofenceRequest struct {
	Name         string  `json:"name"`
	PlaceID      string  `json:"place_id"`
	CenterLat    float64 `json:"center_lat"`
	CenterLng    float64 `json:"center_lng"`
	RadiusMeters float64 `json:"radius_meters"`
}

func (s *Server) createGeofence(w http.ResponseWriter, r *http.Request) {
	var req createGeofenceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	g, err := s.svc.CreateGeofence(model.Geofence{
		Name:         req.Name,
		PlaceID:      req.PlaceID,
		CenterLat:    req.CenterLat,
		CenterLng:    req.CenterLng,
		RadiusMeters: req.RadiusMeters,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, g)
}

func (s *Server) listGeofences(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListGeofences())
}

func (s *Server) getGeofence(w http.ResponseWriter, r *http.Request) {
	g, err := s.svc.GetGeofence(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

func (s *Server) updateGeofence(w http.ResponseWriter, r *http.Request) {
	var req createGeofenceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	g, err := s.svc.UpdateGeofence(r.PathValue("id"), model.Geofence{
		Name:         req.Name,
		CenterLat:    req.CenterLat,
		CenterLng:    req.CenterLng,
		RadiusMeters: req.RadiusMeters,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

func (s *Server) deleteGeofence(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteGeofence(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) checkPoint(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	httpx.OK(w, s.svc.CheckPointInFences(lat, lng))
}
