package task1

// Celsius — температура в градусах Цельсия.
type Celsius float64

// Fahrenheit переводит в градусы Фаренгейта.
func (c Celsius) Fahrenheit() float64 {
	// TODO
	return -999
}

// Kelvin переводит в кельвины.
func (c Celsius) Kelvin() float64 {
	// TODO
	return -999
}

// IsFreezing возвращает true при температуре <= 0.
func (c Celsius) IsFreezing() bool {
	// TODO
	return false
}

// IsBoiling возвращает true при температуре >= 100.
func (c Celsius) IsBoiling() bool {
	// TODO
	return false
}
