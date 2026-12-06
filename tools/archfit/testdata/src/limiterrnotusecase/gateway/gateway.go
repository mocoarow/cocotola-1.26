package gateway

import "limiterrnotusecase/domain"

func Create() error {
	return domain.ErrOwnedWorkbookLimitReached
}
