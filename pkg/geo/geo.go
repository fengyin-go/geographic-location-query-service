// Package geo 提供地理位置计算工具。
package geo

import "math"

// EarthRadiusMeters 地球平均半径（米）。
const EarthRadiusMeters = 6371000.0

// DistanceMeters 使用 Haversine 公式计算两点球面距离（米）。
func DistanceMeters(lat1, lng1, lat2, lng2 float64) float64 {
	rad := math.Pi / 180
	lat1, lng1, lat2, lng2 = lat1*rad, lng1*rad, lat2*rad, lng2*rad
	dLat := lat2 - lat1
	dLng := lng2 - lng1
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return EarthRadiusMeters * c
}

// WithinCircle 判断点 (lat,lng) 是否落在以 (centerLat,centerLng) 为圆心、
// radiusMeters 为半径的圆内。
func WithinCircle(lat, lng, centerLat, centerLng, radiusMeters float64) bool {
	return DistanceMeters(lat, lng, centerLat, centerLng) <= radiusMeters
}

// ValidLatLng 校验纬度与经度范围。
func ValidLatLng(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// DestinationPoint 从起点沿给定方位角（度）前进 distanceMeters 米，返回终点坐标。
func DestinationPoint(lat, lng, bearingDeg, distanceMeters float64) (float64, float64) {
	rad := math.Pi / 180
	angular := distanceMeters / EarthRadiusMeters
	bearing := bearingDeg * rad
	lat1, lng1 := lat*rad, lng*rad
	lat2 := math.Asin(math.Sin(lat1)*math.Cos(angular) +
		math.Cos(lat1)*math.Sin(angular)*math.Cos(bearing))
	lng2 := lng1 + math.Atan2(math.Sin(bearing)*math.Sin(angular)*math.Cos(lat1),
		math.Cos(angular)-math.Sin(lat1)*math.Sin(lat2))
	return lat2 / rad, lng2 / rad
}

// BoundingBox 返回以 (lat,lng) 为中心、radiusMeters 为半径的经纬度包围盒。
func BoundingBox(lat, lng, radiusMeters float64) (minLat, minLng, maxLat, maxLng float64) {
	rad := math.Pi / 180
	angular := radiusMeters / EarthRadiusMeters
	latR, lngR := lat*rad, lng*rad
	minLat = latR - angular
	maxLat = latR + angular
	deltaLng := math.Asin(math.Sin(angular) / math.Cos(latR))
	minLng = lngR - deltaLng
	maxLng = lngR + deltaLng
	return minLat / rad, minLng / rad, maxLat / rad, maxLng / rad
}
