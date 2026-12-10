package usecase

import "limiterrdisabled/domain"

func Create() error {
	return domain.ErrOwnedWorkbookLimitReached
}
