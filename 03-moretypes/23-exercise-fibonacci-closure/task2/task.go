package task2

// fibonacci — генератор чисел Фибоначчи (неэкспортируемый).
func fibonacci() func() int {
	return func() int { return -1 } // TODO
}

// FibN возвращает первые n чисел Фибоначчи.
func FibN(n int) []int {
	// TODO
	return nil
}

// FibAt возвращает n-е число Фибоначчи (0-based).
func FibAt(n int) int {
	// TODO
	return -1
}

// SumFib возвращает сумму первых n чисел Фибоначчи.
func SumFib(n int) int {
	// TODO
	return -1
}
