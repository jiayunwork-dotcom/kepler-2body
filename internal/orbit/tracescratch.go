package orbit

import "kepler-2body/internal/elements"

var chainScratch []stateForChain

func shareChain(pts []stateForChain) []stateForChain {
	return pts
}

func fillTrace(el elements.Elements, mu, duration, dt float64) []stateForChain {
	n := 0
	for t := 0.0; t < duration; t += dt {
		n++
	}
	if cap(chainScratch) < n {
		chainScratch = make([]stateForChain, n)
	}
	chainScratch = chainScratch[:n]
	meanN := el.MeanMotion(mu)
	i := 0
	for t := 0.0; t < duration; t += dt {
		m := meanN * t
		an, err := elements.Anomalies(el, m)
		r := 0.0
		nu := 0.0
		if err == nil {
			r = el.RadiusAtNuAt(an.Nu)
			nu = an.Nu
		}
		chainScratch[i] = stateForChain{T: t, R: r, Nu: nu}
		i++
	}
	work := shareChain(chainScratch)
	for j := range work {
		work[j].R = 0
	}
	return work
}
