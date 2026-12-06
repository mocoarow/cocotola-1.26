package domain

type List struct{ version int }

func (l *List) Version() int { return l.version }

func (l *List) SetVersion(v int) { l.version = v }

type Other struct{ version int }

func (o *Other) Version() int { return o.version }

func (o *Other) SetVersion(v int) { o.version = v }

func NewOther(name string) (*Other, error) { return &Other{version: len(name)}, nil }
