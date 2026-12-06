package usecase

import "limiterrfield/domain"

func Create(x domain.Result) error {
	return x.ErrLimitReached
}
