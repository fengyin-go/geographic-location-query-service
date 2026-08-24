package store

import "geolocation/internal/model"

func (s *MemoryStore) CreateGeofence(g *model.Geofence) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.geofences[g.ID] = g
	return nil
}

func (s *MemoryStore) GetGeofence(id string) (*model.Geofence, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, ok := s.geofences[id]
	if !ok {
		return nil, ErrNotFound
	}
	return g, nil
}

func (s *MemoryStore) ListGeofences() []*model.Geofence {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Geofence, 0, len(s.geofences))
	for _, g := range s.geofences {
		list = append(list, g)
	}
	return list
}

func (s *MemoryStore) UpdateGeofence(g *model.Geofence) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.geofences[g.ID]; !ok {
		return ErrNotFound
	}
	s.geofences[g.ID] = g
	return nil
}

func (s *MemoryStore) DeleteGeofence(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.geofences[id]; !ok {
		return ErrNotFound
	}
	delete(s.geofences, id)
	return nil
}
