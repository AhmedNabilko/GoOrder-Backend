package geo

import "errors"

// GeoPoint represents a latitude/longitude coordinate.
type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Validate ensures coordinates are within valid ranges.
// Latitude must be in [-90, 90] and longitude in [-180, 180].
func (g GeoPoint) Validate() error {
	if g.Lat < -90 || g.Lat > 90 {
		return errors.New("latitude must be between -90 and 90")
	}
	if g.Lng < -180 || g.Lng > 180 {
		return errors.New("longitude must be between -180 and 180")
	}
	return nil
}
