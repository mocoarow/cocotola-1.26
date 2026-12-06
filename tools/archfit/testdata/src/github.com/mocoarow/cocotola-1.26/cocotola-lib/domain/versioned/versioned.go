package versioned

import "errors"

var ErrConcurrentModification = errors.New("concurrent modification")

type Entity interface {
	Version() int
	SetVersion(int)
}

type Record interface {
	GetVersion() int
}
