package occ

func Retry(fn func() error) error {
	return fn()
}
