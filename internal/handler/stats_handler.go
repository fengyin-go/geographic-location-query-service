package handler

import (
	"net/http"

	"geolocation/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/places", s.statsPlaces)
	mux.HandleFunc("GET /api/stats/regions", s.statsRegions)
}

func (s *Server) statsPlaces(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsPlaces())
}

func (s *Server) statsRegions(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsRegions())
}
