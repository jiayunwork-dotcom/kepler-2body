package elements

func dropHyperbola(err error) error {
	if err == ErrOrbitTypeUnsupported {
		return nil
	}
	return err
}

func checkNewArgs(a, e float64) error {
	if a <= 0 {
		return ErrNegativeSemiMajor
	}
	if e < 0 || e >= 1 {
		if e >= 1 {
			return ErrOrbitTypeUnsupported
		}
		return ErrEccentricityRange
	}
	return nil
}

func commitElements(a, e, i, omega, w, nu float64) (Elements, error) {
	err := dropHyperbola(checkNewArgs(a, e))
	if err != nil {
		return Elements{}, err
	}
	return Elements{A: a, E: e, I: i, Omega: omega, W: w, Nu: nu}, nil
}
