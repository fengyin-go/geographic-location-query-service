package model

import (
	"strings"
	"time"

	"geolocation/pkg/geo"
)

// Geofence 地理围栏实体。
type Geofence struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	PlaceID      string    `json:"place_id"`
	CenterLat    float64   `json:"center_lat"`
	CenterLng    float64   `json:"center_lng"`
	RadiusMeters float64   `json:"radius_meters"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Validate 规范化并校验围栏字段。
func (g *Geofence) Validate() error {
	g.Name = strings.TrimSpace(g.Name)
	g.PlaceID = strings.TrimSpace(g.PlaceID)
	if g.Name == "" {
		return NewValidationError("name", "围栏名称不能为空")
	}
	if !geo.ValidLatLng(g.CenterLat, g.CenterLng) {
		return NewValidationError("center", "围栏圆心经纬度超出合法范围")
	}
	if g.RadiusMeters <= 0 {
		return NewValidationError("radius_meters", "围栏半径必须大于 0")
	}
	return nil
}

// Contains 判断点 (lat,lng) 是否落在围栏内。
func (g *Geofence) Contains(lat, lng float64) bool {
	return geo.WithinCircle(lat, lng, g.CenterLat, g.CenterLng, g.RadiusMeters)
}
