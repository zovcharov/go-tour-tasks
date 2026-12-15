package task2

// Adder возвращает функцию, прибавляющую n.
func Adder(n int) func(int) int {
	return func(x int) int { return -1 } // TODO
}

// Multiplier возвращает функцию, умножающую на k.
func Multiplier(k int) func(int) int {
	return func(x int) int { return -1 } // TODO
}

// Operation возвращает функцию для операции "+", "-" или "*".
func Operation(op string) func(int, int) int {
	return func(a, b int) int { return -1 } // TODO
}
