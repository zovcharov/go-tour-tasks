package task4

// IsEven возвращает true, если n чётное.
func IsEven(n int) bool {
	if n % 2 == 0 {
		return true
	}

	return false
}

// IsOdd возвращает true, если n нечётное.
// Реализуйте через IsEven.
func IsOdd(n int) bool {
	return !IsEven(n)
}
