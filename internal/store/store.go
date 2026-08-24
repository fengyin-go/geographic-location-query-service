// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"geolocation/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// 地点
	CreatePlace(p *model.Place) error
	GetPlace(id string) (*model.Place, error)
	ListPlaces() []*model.Place
	UpdatePlace(p *model.Place) error
	DeletePlace(id string) error

	// 区域
	CreateRegion(r *model.Region) error
	GetRegion(id string) (*model.Region, error)
	GetRegionByCode(code string) (*model.Region, error)
	ListRegions() []*model.Region
	UpdateRegion(r *model.Region) error
	DeleteRegion(id string) error

	// 坐标点
	CreateCoordinate(c *model.Coordinate) error
	GetCoordinate(id string) (*model.Coordinate, error)
	ListCoordinates() []*model.Coordinate
	ListCoordinatesByPlace(placeID string) []*model.Coordinate
	UpdateCoordinate(c *model.Coordinate) error
	DeleteCoordinate(id string) error

	// 地理围栏
	CreateGeofence(g *model.Geofence) error
	GetGeofence(id string) (*model.Geofence, error)
	ListGeofences() []*model.Geofence
	UpdateGeofence(g *model.Geofence) error
	DeleteGeofence(id string) error
}
