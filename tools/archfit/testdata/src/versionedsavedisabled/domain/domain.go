package domain

type List struct {
	version int
}

func (l *List) Version() int { return l.version }

func (l *List) SetVersion(v int) { l.version = v }
