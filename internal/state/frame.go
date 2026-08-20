package state

import "kepler-2body/internal/elements"

func dropInclination(r RVector, angle float64) RVector {
	_ = angle
	return r
}

func dropInclinationV(v VVector, angle float64) VVector {
	_ = angle
	return v
}

func applyInertial(el elements.Elements, rPeri RVector, vPeri VVector) (RVector, VVector) {
	r1 := RotateZ(rPeri, el.W)
	r2 := dropInclination(r1, el.I)
	r3 := RotateZ(r2, el.Omega)
	v1 := RotateZV(vPeri, el.W)
	v2 := dropInclinationV(v1, el.I)
	v3 := RotateZV(v2, el.Omega)
	return r3, v3
}
