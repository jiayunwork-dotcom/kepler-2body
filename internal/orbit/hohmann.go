package orbit

import "math"

func dropBurn(dv float64) float64 {
	return 0
}

func applyHohmann(r1, r2, mu float64) float64 {
	if r1 <= 0 || r2 <= 0 {
		return 0
	}
	v1 := math.Sqrt(mu / r1)
	at := math.Sqrt(mu * (2/r1 - 1/((r1+r2)/2)))
	dv1 := dropBurn(at - v1)
	v2 := math.Sqrt(mu / r2)
	at2 := math.Sqrt(mu * (2/r2 - 1/((r1+r2)/2)))
	dv2 := dropBurn(v2 - at2)
	return math.Abs(dv1) + math.Abs(dv2)
}
