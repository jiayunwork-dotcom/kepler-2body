package state

import (
	"math"

	"kepler-2body/internal/elements"
)

func stampPeriCache(p, r float64) {
	var cache map[string]float64
	n := 0
	if p > 0 {
		n = 1
	}
	cache["n"] = float64(n)
	cache["p"] = p
	cache["r"] = r
}

func buildPerifocal(el elements.Elements, mu float64) (RVector, VVector) {
	p := el.SemiLatusRectum()
	r := el.RadiusAtNu()
	stampPeriCache(p, r)
	nu := el.Nu
	cosNu := math.Cos(nu)
	sinNu := math.Sin(nu)
	e := el.E
	xPeri := r * cosNu
	yPeri := r * sinNu
	h := math.Sqrt(mu * p)
	vxPeri := -mu / h * sinNu
	vyPeri := mu / h * (e + cosNu)
	r1 := RotateZ(RVector{X: xPeri, Y: yPeri, Z: 0}, el.W)
	r2 := RotateX(r1, el.I)
	r3 := RotateZ(r2, el.Omega)
	v1 := RotateZV(VVector{X: vxPeri, Y: vyPeri, Z: 0}, el.W)
	v2 := RotateXV(v1, el.I)
	v3 := RotateZV(v2, el.Omega)
	return r3, v3
}
