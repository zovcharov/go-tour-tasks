package task4

// Compose возвращает композицию f(g(x)).
func Compose(f, g func(int) int) func(int) int {
	return func(x int) int { return -1 } // TODO
}

// Pipe возвращает композицию слева направо: сначала f, потом g.
func Pipe(fs ...func(int) int) func(int) int {
	return func(x int) int { return -1 } // TODO
}
