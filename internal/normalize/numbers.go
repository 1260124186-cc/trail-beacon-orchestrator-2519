package normalize

import "math"

func Coordinate(value float64) float64 { return math.Round(value*1_000_000) / 1_000_000 }
func Battery(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
func Temperature(value float64) float64 { return math.Round(value*10) / 10 }
func NearZero(value float64) bool       { return math.Abs(value) < 0.000001 }
func InCoordinateRange(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
