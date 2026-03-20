package services

import (
	"math"
)

// DistanceCalculator provides methods for calculating distances between geographic coordinates
type DistanceCalculator struct{}

// NewDistanceCalculator creates a new DistanceCalculator
func NewDistanceCalculator() *DistanceCalculator {
	return &DistanceCalculator{}
}

// HaversineDistance calculates the distance between two points in kilometers using the Haversine formula
// Accurate to within 0.5% for distances < 1000km
func (dc *DistanceCalculator) HaversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKM = 6371.0

	// Convert degrees to radians
	lat1Rad := lat1 * math.Pi / 180.0
	lng1Rad := lng1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0
	lng2Rad := lng2 * math.Pi / 180.0

	// Haversine formula
	dLat := lat2Rad - lat1Rad
	dLng := lng2Rad - lng1Rad

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKM * c
}

// IsWithinRadius checks if a point is within a certain radius of another point
func (dc *DistanceCalculator) IsWithinRadius(lat1, lng1, lat2, lng2, radiusKM float64) bool {
	distance := dc.HaversineDistance(lat1, lng1, lat2, lng2)
	return distance <= radiusKM
}

// BoundingBox calculates a bounding box around a center point
// Returns (minLat, maxLat, minLng, maxLng)
func (dc *DistanceCalculator) BoundingBox(centerLat, centerLng, radiusKM float64) (float64, float64, float64, float64) {
	// Approximate: 1 degree latitude ≈ 111 km
	// 1 degree longitude ≈ 111 km * cos(latitude)
	latDelta := radiusKM / 111.0
	lngDelta := radiusKM / (111.0 * math.Cos(centerLat*math.Pi/180.0))

	minLat := centerLat - latDelta
	maxLat := centerLat + latDelta
	minLng := centerLng - lngDelta
	maxLng := centerLng + lngDelta

	return minLat, maxLat, minLng, maxLng
}
