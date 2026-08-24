package service

import (
	"sort"
	"time"

	"geolocation/internal/model"
	"geolocation/pkg/geo"
	"geolocation/pkg/idgen"
)

// CoordinateDistance 坐标点及其到某参考点的距离。
type CoordinateDistance struct {
	Coordinate *model.Coordinate `json:"coordinate"`
	Distance   float64           `json:"distance_meters"`
}

// CreateCoordinate 创建坐标点。
func (s *Service) CreateCoordinate(input model.Coordinate) (*model.Coordinate, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.PlaceID != "" {
		if _, err := s.store.GetPlace(input.PlaceID); err != nil {
			return nil, model.NewValidationError("place_id", "关联地点不存在")
		}
	}
	c := &model.Coordinate{
		ID:        idgen.Hex(),
		Label:     input.Label,
		PlaceID:   input.PlaceID,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateCoordinate(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetCoordinate 按 ID 获取坐标点。
func (s *Service) GetCoordinate(id string) (*model.Coordinate, error) {
	return s.store.GetCoordinate(id)
}

// ListCoordinates 返回全部坐标点。
func (s *Service) ListCoordinates() []*model.Coordinate {
	return s.store.ListCoordinates()
}

// ListCoordinatesByPlace 返回某地点关联的坐标点。
func (s *Service) ListCoordinatesByPlace(placeID string) []*model.Coordinate {
	return s.store.ListCoordinatesByPlace(placeID)
}

// UpdateCoordinate 更新坐标点。
func (s *Service) UpdateCoordinate(id string, input model.Coordinate) (*model.Coordinate, error) {
	existing, err := s.store.GetCoordinate(id)
	if err != nil {
		return nil, err
	}
	existing.Label = input.Label
	existing.Latitude = input.Latitude
	existing.Longitude = input.Longitude
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCoordinate(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteCoordinate 删除坐标点。
func (s *Service) DeleteCoordinate(id string) error {
	return s.store.DeleteCoordinate(id)
}

// NearestCoordinates 返回距离参考点最近的 N 个坐标点。
func (s *Service) NearestCoordinates(lat, lng float64, n int) []CoordinateDistance {
	if n <= 0 {
		n = 10
	}
	list := make([]CoordinateDistance, 0)
	for _, c := range s.store.ListCoordinates() {
		list = append(list, CoordinateDistance{
			Coordinate: c,
			Distance:   geo.DistanceMeters(lat, lng, c.Latitude, c.Longitude),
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
