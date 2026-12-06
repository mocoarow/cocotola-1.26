package gateway

import (
	"context"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"
)

type List struct {
	version int
}

func (l *List) Version() int     { return l.version }
func (l *List) SetVersion(v int) { l.version = v }

var _ versioned.Entity = (*List)(nil)

type ListRepository struct{}

func (r *ListRepository) AddEntry(ctx context.Context, id string) error { // want `repomethodsbad/gateway.ListRepository.AddEntry: `
	return nil
}

func (r *ListRepository) DeleteByWorkbookID(ctx context.Context, workbookID string) error { // want `repomethodsbad/gateway.ListRepository.DeleteByWorkbookID: `
	return nil
}

type CounterStore struct{}

func (s *CounterStore) Save(ctx context.Context) error { return nil }

func (s *CounterStore) Increment(ctx context.Context) error { // want `repomethodsbad/gateway.CounterStore.Increment: `
	return nil
}

type baseStore struct{}

func (s *baseStore) Save(ctx context.Context) error { return nil }

type QuestionAPIGateway struct {
	baseStore
}

func (g *QuestionAPIGateway) Claim(ctx context.Context, id string) error { // want `repomethodsbad/gateway.QuestionAPIGateway.Claim: `
	return nil
}

type StatsRepository struct{}

func (r *StatsRepository) IncrementToday(ctx context.Context) error { // want `repomethodsbad/gateway.StatsRepository.IncrementToday: `
	return nil
}
