package lib

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~float32 | ~float64
}

func Lazy[T any](f func() T) func() T {
	var (
		done   bool
		result T
	)
	return func() T {
		if !done {
			result = f()
			f = nil
			done = true
		}
		return result
	}
}
