package model

import (
	"strings"
	"time"

	"geolocation/pkg/geo"
)

// Coordinate 坐标点（兴趣点 POI）实体，可挂靠到某个地点。
type Coordinate struct {
	ID        string    `json:"id"`
	Label     string    `json:"label"`
	PlaceID   string    `json:"place_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate 规范化并校验坐标点字段。
func (c *Coordinate) Validate() error {
	c.Label = strings.TrimSpace(c.Label)
	c.PlaceID = strings.TrimSpace(c.PlaceID)
	if c.Label == "" {
		return NewValidationError("label", "坐标点名称不能为空")
	}
	if !geo.ValidLatLng(c.Latitude, c.Longitude) {
		return NewValidationError("location", "经纬度超出合法范围")
	}
	return nil
}
