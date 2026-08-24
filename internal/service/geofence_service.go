package service

import (
	"time"

	"geolocation/internal/model"
	"geolocation/pkg/idgen"
)

// CreateGeofence 创建地理围栏。
func (s *Service) CreateGeofence(input model.Geofence) (*model.Geofence, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.PlaceID != "" {
		if _, err := s.store.GetPlace(input.PlaceID); err != nil {
			return nil, model.NewValidationError("place_id", "关联地点不存在")
		}
	}
	now := time.Now()
	g := &model.Geofence{
		ID:           idgen.Hex(),
		Name:         input.Name,
		PlaceID:      input.PlaceID,
		CenterLat:    input.CenterLat,
		CenterLng:    input.CenterLng,
		RadiusMeters: input.RadiusMeters,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateGeofence(g); err != nil {
		return nil, err
	}
	return g, nil
}

// GetGeofence 按 ID 获取围栏。
func (s *Service) GetGeofence(id string) (*model.Geofence, error) {
	return s.store.GetGeofence(id)
}

// ListGeofences 返回全部围栏。
func (s *Service) ListGeofences() []*model.Geofence {
	return s.store.ListGeofences()
}

// UpdateGeofence 更新围栏可编辑字段。
func (s *Service) UpdateGeofence(id string, input model.Geofence) (*model.Geofence, error) {
	existing, err := s.store.GetGeofence(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.CenterLat = input.CenterLat
	existing.CenterLng = input.CenterLng
	existing.RadiusMeters = input.RadiusMeters
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateGeofence(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteGeofence 删除围栏。
func (s *Service) DeleteGeofence(id string) error {
	return s.store.DeleteGeofence(id)
}

// CheckPointInFences 返回包含某点的全部围栏。
func (s *Service) CheckPointInFences(lat, lng float64) []*model.Geofence {
	hit := make([]*model.Geofence, 0)
	for _, g := range s.store.ListGeofences() {
		if g.Contains(lat, lng) {
			hit = append(hit, g)
		}
	}
	return hit
}
