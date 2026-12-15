package task1

// IPAddr — IPv4-адрес.
type IPAddr [4]byte

// String возвращает "127.0.0.1" (через strings.Builder + strconv.Itoa).
func (ip IPAddr) String() string {
	// TODO
	return ""
}

// ParseIP разбирает строку в IPAddr.
func ParseIP(s string) (IPAddr, bool) {
	// TODO
	return IPAddr{}, false
}
