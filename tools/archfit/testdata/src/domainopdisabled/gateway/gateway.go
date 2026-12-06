package gateway

import "domainopok/domain"

func Add(list *domain.List, id int) {
	list.Add(id)
}
