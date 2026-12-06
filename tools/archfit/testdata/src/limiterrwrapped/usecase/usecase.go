package usecase

import (
	"fmt"

	"limiterrwrapped/domain"
)

func Create() error {
	return fmt.Errorf("x: %w", domain.ErrDuplicateName) // want `limiterrwrapped/usecase.Create: a usecase must not return`
}
