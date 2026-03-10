package geo

// GeoPoint represents a latitude/longitude coordinate.
type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// IsPointInPolygon returns true if (lat, lng) is inside the polygon
// using the ray-casting (even-odd rule) algorithm.
// Returns false for polygons with fewer than 3 points.
func IsPointInPolygon(lat, lng float64, polygon []GeoPoint) bool {
	n := len(polygon)
	if n < 3 {
		return false
	}
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := polygon[i].Lng, polygon[i].Lat
		xj, yj := polygon[j].Lng, polygon[j].Lat
		if ((yi > lat) != (yj > lat)) && (lng < (xj-xi)*(lat-yi)/(yj-yi)+xi) {
			inside = !inside
		}
		j = i
	}
	return inside
}
