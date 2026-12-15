package task2

// Kilometers — расстояние в километрах.
type Kilometers float64

// Miles — расстояние в милях.
type Miles float64

// Miles переводит километры в мили.
func (k Kilometers) Miles() Miles {
	// TODO
	return -1
}

// Kilometers переводит мили в километры.
func (m Miles) Kilometers() Kilometers {
	// TODO
	return -1
}

// IsLongerThan сравнивает километры с милями.
func (k Kilometers) IsLongerThan(m Miles) bool {
	// TODO
	return false
}
