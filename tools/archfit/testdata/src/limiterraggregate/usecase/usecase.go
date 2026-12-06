package usecase

import "limiterraggregate/domain"

func Add(list *domain.List, x int) error {
	if err := list.Add(x); err != nil {
		return err
	}

	return nil
}
