package store

import "geolocation/internal/model"

func (s *MemoryStore) CreateCoordinate(c *model.Coordinate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.coordinates[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCoordinate(id string) (*model.Coordinate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.coordinates[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCoordinates() []*model.Coordinate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Coordinate, 0, len(s.coordinates))
	for _, c := range s.coordinates {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) ListCoordinatesByPlace(placeID string) []*model.Coordinate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Coordinate, 0)
	for _, c := range s.coordinates {
		if c.PlaceID == placeID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) UpdateCoordinate(c *model.Coordinate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.coordinates[c.ID]; !ok {
		return ErrNotFound
	}
	s.coordinates[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCoordinate(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.coordinates[id]; !ok {
		return ErrNotFound
	}
	delete(s.coordinates, id)
	return nil
}
