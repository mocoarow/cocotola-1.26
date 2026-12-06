package usecase

import "limiterrexceed/domain"

func Create() error {
	return domain.ErrQuotaExceeded // want `limiterrexceed/usecase.Create: a usecase must not return`
}
