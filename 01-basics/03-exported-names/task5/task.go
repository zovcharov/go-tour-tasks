package task5

// sum3 возвращает сумму трёх чисел. Неэкспортируемая функция.
func sum3(a, b, c float64) float64 {
	return a + b + c
}

// Average3 возвращает среднее арифметическое трёх чисел.
func Average3(a, b, c float64) float64 {
	return sum3(a, b, c) / 3
}
