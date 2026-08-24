package service

import (
	"sort"
	"time"

	"geolocation/internal/model"
	"geolocation/pkg/geo"
	"geolocation/pkg/idgen"
)

// PlaceDistance 地点及其到某参考点的距离。
type PlaceDistance struct {
	Place    *model.Place `json:"place"`
	Distance float64      `json:"distance_meters"`
}

// CreatePlace 创建地点。
func (s *Service) CreatePlace(input model.Place) (*model.Place, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	p := &model.Place{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		Category:    input.Category,
		Latitude:    input.Latitude,
		Longitude:   input.Longitude,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreatePlace(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetPlace 按 ID 获取地点。
func (s *Service) GetPlace(id string) (*model.Place, error) {
	return s.store.GetPlace(id)
}

// ListPlaces 按筛选条件分页查询地点。
func (s *Service) ListPlaces(filter model.PlaceFilter, page, size int) ([]*model.Place, int, error) {
	all := s.store.ListPlaces()
	matched := make([]*model.Place, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Place{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdatePlace 更新地点可编辑字段。
func (s *Service) UpdatePlace(id string, input model.Place) (*model.Place, error) {
	existing, err := s.store.GetPlace(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Description = input.Description
	existing.Category = input.Category
	existing.Latitude = input.Latitude
	existing.Longitude = input.Longitude
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePlace(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeletePlace 删除地点。
func (s *Service) DeletePlace(id string) error {
	return s.store.DeletePlace(id)
}

// NearestPlaces 返回距离参考点最近的 N 个地点（按距离升序）。
func (s *Service) NearestPlaces(lat, lng float64, n int) []PlaceDistance {
	if n <= 0 {
		n = 10
	}
	list := make([]PlaceDistance, 0)
	for _, p := range s.store.ListPlaces() {
		list = append(list, PlaceDistance{
			Place:    p,
			Distance: geo.DistanceMeters(lat, lng, p.Latitude, p.Longitude),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Distance < list[j].Distance
	})
	if len(list) > n {
		list = list[:n]
	}
	return list
}

// PlacesWithinRadius 返回距离参考点 radiusMeters 内的全部地点（按距离升序）。
func (s *Service) PlacesWithinRadius(lat, lng, radiusMeters float64) []PlaceDistance {
	list := make([]PlaceDistance, 0)
	for _, p := range s.store.ListPlaces() {
		d := geo.DistanceMeters(lat, lng, p.Latitude, p.Longitude)
		if d <= radiusMeters {
			list = append(list, PlaceDistance{Place: p, Distance: d})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Distance < list[j].Distance
	})
	return list
}

// PlaceDetail 地点聚合详情。
type PlaceDetail struct {
	Place       *model.Place        `json:"place"`
	Coordinates []*model.Coordinate `json:"coordinates"`
	Geofences   []*model.Geofence   `json:"geofences"`
}

// GetPlaceDetail 返回地点及其坐标点、覆盖它的围栏。
func (s *Service) GetPlaceDetail(id string) (*PlaceDetail, error) {
	p, err := s.store.GetPlace(id)
	if err != nil {
		return nil, err
	}
	return &PlaceDetail{
		Place:       p,
		Coordinates: s.store.ListCoordinatesByPlace(id),
		Geofences:   s.CheckPointInFences(p.Latitude, p.Longitude),
	}, nil
}

// DistanceMatrixEntry 两地点间的距离记录。
type DistanceMatrixEntry struct {
	FromID   string  `json:"from_id"`
	FromName string  `json:"from_name"`
	ToID     string  `json:"to_id"`
	ToName   string  `json:"to_name"`
	Distance float64 `json:"distance_meters"`
}

// DistanceMatrix 计算给定地点两两之间的距离。
func (s *Service) DistanceMatrix(placeIDs []string) []DistanceMatrixEntry {
	places := make([]*model.Place, 0, len(placeIDs))
	for _, id := range placeIDs {
		if p, err := s.store.GetPlace(id); err == nil {
			places = append(places, p)
		}
	}
	entries := make([]DistanceMatrixEntry, 0)
	for i, a := range places {
		for j, b := range places {
			if i == j {
				continue
			}
			entries = append(entries, DistanceMatrixEntry{
				FromID:   a.ID,
				FromName: a.Name,
				ToID:     b.ID,
				ToName:   b.Name,
				Distance: geo.DistanceMeters(a.Latitude, a.Longitude, b.Latitude, b.Longitude),
			})
		}
	}
	return entries
}
