package firestoresave

import (
	"context"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"
)

type SaveArgs[R versioned.Record] struct {
	Entity    versioned.Entity
	NewRecord R
}

func SaveVersioned[R versioned.Record](ctx context.Context, args SaveArgs[R]) error {
	return nil
}
