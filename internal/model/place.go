package model

import (
	"strings"
	"time"

	"geolocation/pkg/geo"
)

// 地点分类常量。
const (
	PlaceCategoryPark       = "park"
	PlaceCategoryShop       = "shop"
	PlaceCategoryRestaurant = "restaurant"
	PlaceCategorySchool     = "school"
	PlaceCategoryOther      = "other"
)

// Place 地点实体。
type Place struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验地点字段。
func (p *Place) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.Category = strings.TrimSpace(p.Category)
	if p.Name == "" {
		return NewValidationError("name", "地点名称不能为空")
	}
	if p.Category == "" {
		p.Category = PlaceCategoryOther
	}
	if !geo.ValidLatLng(p.Latitude, p.Longitude) {
		return NewValidationError("location", "经纬度超出合法范围")
	}
	return nil
}

// PlaceFilter 地点列表筛选条件。
type PlaceFilter struct {
	Category string
	Keyword  string
}

// Match 判断地点是否命中筛选条件。
func (f PlaceFilter) Match(p *Place) bool {
	if f.Category != "" && p.Category != f.Category {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) &&
			!strings.Contains(strings.ToLower(p.Description), k) {
			return false
		}
	}
	return true
}
