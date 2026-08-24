package store

import "geolocation/internal/model"

func (s *MemoryStore) CreatePlace(p *model.Place) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.places[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPlace(id string) (*model.Place, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.places[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPlaces() []*model.Place {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Place, 0, len(s.places))
	for _, p := range s.places {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePlace(p *model.Place) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.places[p.ID]; !ok {
		return ErrNotFound
	}
	s.places[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePlace(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.places[id]; !ok {
		return ErrNotFound
	}
	delete(s.places, id)
	return nil
}
