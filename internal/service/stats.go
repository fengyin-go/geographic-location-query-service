package service

// PlaceStats 地点维度统计。
type PlaceStats struct {
	TotalPlaces      int            `json:"total_places"`
	ByCategory       map[string]int `json:"by_category"`
	TotalCoordinates int            `json:"total_coordinates"`
	TotalGeofences   int            `json:"total_geofences"`
	TotalRegions     int            `json:"total_regions"`
}

// StatsPlaces 返回地点、坐标、围栏与区域的汇总统计。
func (s *Service) StatsPlaces() PlaceStats {
	stats := PlaceStats{
		ByCategory: make(map[string]int),
	}
	for _, p := range s.store.ListPlaces() {
		stats.TotalPlaces++
		stats.ByCategory[p.Category]++
	}
	stats.TotalCoordinates = len(s.store.ListCoordinates())
	stats.TotalGeofences = len(s.store.ListGeofences())
	stats.TotalRegions = len(s.store.ListRegions())
	return stats
}

// RegionStats 区域维度统计。
type RegionStats struct {
	Total    int         `json:"total"`
	ByLevel  map[int]int `json:"by_level"`
	MaxDepth int         `json:"max_depth"`
}

// StatsRegions 统计区域数量与层级分布。
func (s *Service) StatsRegions() RegionStats {
	stats := RegionStats{ByLevel: make(map[int]int)}
	for _, r := range s.store.ListRegions() {
		stats.Total++
		stats.ByLevel[r.Level]++
		if r.Level > stats.MaxDepth {
			stats.MaxDepth = r.Level
		}
	}
	return stats
}
