package retry

func Retry(fn func() error) error {
	return fn()
}
