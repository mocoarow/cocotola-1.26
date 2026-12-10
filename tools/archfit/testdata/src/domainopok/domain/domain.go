package domain

type AudioID int

type Question struct {
	id    int
	audio AudioID
}

type List struct {
	ids []int
}

func (q *Question) ID() int { return q.id }

func (q *Question) SetAudio(a AudioID) { q.audio = a }

func (q *Question) IsExpired(now int) bool { return now > q.id }

func (q *Question) Reset() { q.audio = 0 }

func (l *List) Add(id int) { l.ids = append(l.ids, id) }

func (l List) Has(id int) bool { return len(l.ids) > id }

func (l List) Count(id int) int { return len(l.ids) + id }
