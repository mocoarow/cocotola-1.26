package gateway

import "domainopbad/domain"

type ListRepository struct{}

func (r *ListRepository) Create(list *domain.List, id int) {
	list.Add(id) // want `domainopbad/gateway.ListRepository.Create: `
	func() {
		list.Add(id + 1) // want `domainopbad/gateway.ListRepository.Create: `
	}()
}

func Helper(list *domain.List) {
	list.Add(1) // want `domainopbad/gateway.Helper: `
}
