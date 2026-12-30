package task3

// abs возвращает модуль числа. Неэкспортируемая функция.
func abs(x int) int {
	if x < 0 {
		return x * -1
	}

	return x
}

// AbsDiff возвращает модуль разности |a - b|, используя abs.
func AbsDiff(a, b int) int {
	return abs(a - b)
}
