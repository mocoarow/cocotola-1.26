package domain

type User struct{ version int }

func (u *User) Version() int { return u.version }

func (u *User) SetVersion(v int) { u.version = v }

type Order struct{ version int }

func (o *Order) Version() int { return o.version }

func (o *Order) SetVersion(v int) { o.version = v }

func NewOrder(name string) (*Order, error) { return &Order{version: len(name)}, nil }
