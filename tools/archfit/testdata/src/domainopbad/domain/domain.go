package domain

type List struct {
	ids []int
}

func (l *List) Add(id int) { l.ids = append(l.ids, id) }
