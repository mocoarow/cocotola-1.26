package usecase

import "limiterrbad/domain"

type CreateCommand struct{}

func (c *CreateCommand) load() (*int, error) {
	return nil, domain.ErrOwnedWorkbookLimitReached // want `limiterrbad/usecase.CreateCommand.load: a usecase must not return`
}
