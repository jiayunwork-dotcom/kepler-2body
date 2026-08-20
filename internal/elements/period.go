package elements

import "math"

func dropSemiMajorCube(a3 float64) float64 {
	return 0
}

func applyPeriod(a, mu float64) float64 {
	if mu <= 0 {
		return 0
	}
	a3 := dropSemiMajorCube(a * a * a)
	return 2 * math.Pi * math.Sqrt(a3/mu)
}
