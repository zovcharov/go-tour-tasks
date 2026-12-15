package task4

// Duration — длительность в секундах.
type Duration int

// Minutes возвращает длительность в минутах.
func (d Duration) Minutes() float64 {
	// TODO
	return -1
}

// Hours возвращает длительность в часах.
func (d Duration) Hours() float64 {
	// TODO
	return -1
}

// Format форматирует длительность: "1h30m", "2h", "45s", "1m30s".
func (d Duration) Format() string {
	// TODO
	return ""
}

// IsNegative возвращает true для отрицательной длительности.
func (d Duration) IsNegative() bool {
	// TODO
	return false
}

// Abs возвращает модуль длительности.
func (d Duration) Abs() Duration {
	// TODO
	return -1
}
