package task2

// Score — счёт игрока.
type Score struct {
	Points int
}

// Add добавляет очки.
func (s *Score) Add(p int) {
	// TODO
}

// IncrementWrong инкрементирует счёт в map значений.
func IncrementWrong(m map[string]Score, key string) bool {
	// TODO: s := m[key]; s.Add(1); m[key] = s
	return false
}

// IncrementByPointer инкрементирует счёт в map указателей.
func IncrementByPointer(m map[string]*Score, key string) bool {
	// TODO
	return false
}
