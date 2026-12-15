package task3

// Score — балл теста (0-100).
type Score int

// Grade возвращает буквенную оценку.
func (s Score) Grade() string {
	// TODO
	return ""
}

// IsPassing возвращает true при балле >= 60.
func (s Score) IsPassing() bool {
	// TODO
	return false
}

// Percent возвращает долю от 100.
func (s Score) Percent() float64 {
	// TODO
	return -1
}

// Clamp зажимает балл в диапазон 0-100.
func (s Score) Clamp() Score {
	// TODO
	return -1
}
