package task2

// MACAddr — MAC-адрес.
type MACAddr [6]byte

// String возвращает "01:23:45:67:89:ab".
func (m MACAddr) String() string {
	// TODO
	return ""
}

// IsZero возвращает true для нулевого адреса.
func (m MACAddr) IsZero() bool {
	// TODO
	return false
}

// IsMulticast возвращает true, если младший бит первого байта равен 1.
func (m MACAddr) IsMulticast() bool {
	// TODO
	return false
}
