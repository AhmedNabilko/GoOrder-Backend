package geo

import "testing"

func TestIsPointInPolygon(t *testing.T) {
	// Unit square: (0,0)→(0,1)→(1,1)→(1,0) expressed as {Lat, Lng}
	square := []GeoPoint{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 1},
		{Lat: 1, Lng: 1},
		{Lat: 1, Lng: 0},
	}

	// Right triangle: (0,0)→(0,2)→(2,0)
	triangle := []GeoPoint{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 2},
		{Lat: 2, Lng: 0},
	}

	tests := []struct {
		name    string
		lat     float64
		lng     float64
		polygon []GeoPoint
		want    bool
	}{
		{
			name:    "point clearly inside square",
			lat:     0.5,
			lng:     0.5,
			polygon: square,
			want:    true,
		},
		{
			name:    "point clearly outside square",
			lat:     2.0,
			lng:     2.0,
			polygon: square,
			want:    false,
		},
		{
			name:    "point on edge is deterministic",
			lat:     0.0,
			lng:     0.5,
			polygon: square,
			want:    true, // ray-casting: boundary behaviour is consistent (algorithm-defined)
		},
		{
			name:    "degenerate polygon with 2 points returns false",
			lat:     0.5,
			lng:     0.5,
			polygon: []GeoPoint{{Lat: 0, Lng: 0}, {Lat: 1, Lng: 1}},
			want:    false,
		},
		{
			name:    "empty polygon returns false",
			lat:     0.5,
			lng:     0.5,
			polygon: []GeoPoint{},
			want:    false,
		},
		{
			name:    "point inside non-rectangular triangle",
			lat:     0.5,
			lng:     0.5,
			polygon: triangle,
			want:    true,
		},
		{
			name:    "point outside triangle",
			lat:     1.5,
			lng:     1.5,
			polygon: triangle,
			want:    false,
		},
		{
			name:    "nil polygon returns false",
			lat:     0.5,
			lng:     0.5,
			polygon: nil,
			want:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsPointInPolygon(tc.lat, tc.lng, tc.polygon)
			if got != tc.want {
				t.Errorf("IsPointInPolygon(%v, %v) = %v, want %v", tc.lat, tc.lng, got, tc.want)
			}
		})
	}
}
