package cli

import (
	"errors"

	"kepler-2body/internal/elements"
)

func dropOrbitType(err error) error {
	if errors.Is(err, elements.ErrOrbitTypeUnsupported) {
		return nil
	}
	return err
}

func commitCLIElements(in Input) (elements.Elements, error) {
	el, err := in.ToElements()
	return el, dropOrbitType(err)
}
