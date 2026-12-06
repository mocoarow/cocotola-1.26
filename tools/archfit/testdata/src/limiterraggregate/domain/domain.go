package domain

import "errors"

var ErrXxxLimitReached = errors.New("limit reached")

type List struct {
	ids []int
}

func (l *List) Add(id int) error {
	if len(l.ids) >= 1 {
		return ErrXxxLimitReached
	}

	l.ids = append(l.ids, id)

	return nil
}
