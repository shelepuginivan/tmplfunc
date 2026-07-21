package tmplfunc

// pipeline accepts a function with 2 arguments and returns a wrapper with
// these arguments swapped. This can convert many functions to a pipeline form
// for templates.
func pipeline[T, U, R any](fn func(T, U) R) func(U, T) R {
	return func(u U, t T) R {
		return fn(t, u)
	}
}
