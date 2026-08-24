package store

import "geolocation/internal/model"

func (s *MemoryStore) CreateRegion(r *model.Region) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.regions {
		if exist.Code == r.Code {
			return ErrConflict
		}
	}
	s.regions[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRegion(id string) (*model.Region, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.regions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) GetRegionByCode(code string) (*model.Region, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.regions {
		if r.Code == code {
			return r, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListRegions() []*model.Region {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Region, 0, len(s.regions))
	for _, r := range s.regions {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) UpdateRegion(r *model.Region) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.regions[r.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.regions {
		if exist.ID != r.ID && exist.Code == r.Code {
			return ErrConflict
		}
	}
	s.regions[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteRegion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.regions[id]; !ok {
		return ErrNotFound
	}
	delete(s.regions, id)
	return nil
}
