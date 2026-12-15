package task4

// Once возвращает обёртку, вызывающую f только один раз.
func Once(f func()) func() {
	return func() {} // TODO
}

// Memoize кэширует результаты f по аргументу.
func Memoize(f func(int) int) func(int) int {
	return func(x int) int { return -1 } // TODO: map[int]int
}
