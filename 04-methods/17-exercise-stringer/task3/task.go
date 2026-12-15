package task3

// Version — семантическая версия.
type Version struct {
	Major, Minor, Patch int
}

// String возвращает "1.2.3".
func (v Version) String() string {
	// TODO
	return ""
}

// Compare сравнивает версии: -1, 0 или 1.
func (v Version) Compare(other Version) int {
	// TODO
	return 99
}

// IsCompatible: та же Major и v не старше other.
func (v Version) IsCompatible(other Version) bool {
	// TODO
	return false
}

// ParseVersion разбирает "1.2.3".
func ParseVersion(s string) (Version, bool) {
	// TODO
	return Version{}, false
}
