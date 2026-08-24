package store

import (
	"sync"

	"geolocation/internal/model"
)

// MemoryStore 基于内存的 Store 实现，线程安全。
type MemoryStore struct {
	mu          sync.RWMutex
	places      map[string]*model.Place
	regions     map[string]*model.Region
	coordinates map[string]*model.Coordinate
	geofences   map[string]*model.Geofence
}

// NewMemoryStore 构造空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		places:      make(map[string]*model.Place),
		regions:     make(map[string]*model.Region),
		coordinates: make(map[string]*model.Coordinate),
		geofences:   make(map[string]*model.Geofence),
	}
}

var _ Store = (*MemoryStore)(nil)
