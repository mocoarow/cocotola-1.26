package usecase

import "limiterrok/domain"

func Find(ok bool) error {
	if ok {
		return domain.ErrNotFound
	}

	return domain.ErrForbidden
}
