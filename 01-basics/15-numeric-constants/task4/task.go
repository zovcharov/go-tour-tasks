package task4

// Mask — маска младшего байта.
const Mask = 0xFF

// LowByte возвращает младший байт числа.
func LowByte(x int) int {
	// TODO: return x & Mask
	return 0
}

// HighNibble возвращает старшие 4 бита младшего байта.
func HighNibble(x int) int {
	// TODO: return (x & Mask) >> 4
	return 0
}

// LowNibble возвращает младшие 4 бита числа.
func LowNibble(x int) int {
	// TODO: return x & 0x0F
	return 0
}
