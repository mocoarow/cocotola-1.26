package usecase

import "limiterrnoprefix/domain"

func Policy() domain.Policy {
	return domain.DefaultLimitPolicy
}
