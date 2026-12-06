package usecase

import "errors"

var ErrLimitReached = errors.New("limit reached")

func Create() error {
	return ErrLimitReached
}
