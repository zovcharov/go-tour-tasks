package task1

// IPAddr — IPv4-адрес.
type IPAddr [4]byte

// String возвращает адрес в виде "127.0.0.1".
func (ip IPAddr) String() string {
	// TODO
	return ""
}

// IsLoopback возвращает true для адресов 127.x.x.x.
func (ip IPAddr) IsLoopback() bool {
	// TODO
	return false
}

// IsZero возвращает true для адреса 0.0.0.0.
func (ip IPAddr) IsZero() bool {
	// TODO
	return false
}
