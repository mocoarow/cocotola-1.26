package gateway

import "context"

type ListRepository struct{}

func (r *ListRepository) AddEntry(ctx context.Context, id string) error {
	return nil
}

type CounterStore struct{}

func (s *CounterStore) Save(ctx context.Context) error { return nil }

func (s *CounterStore) Increment(ctx context.Context) error {
	return nil
}
