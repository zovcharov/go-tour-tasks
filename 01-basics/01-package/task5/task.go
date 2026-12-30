package task5

// FullName склеивает имя и фамилию через пробел.
// Если одна из частей пустая, пробел не добавляется.
func FullName(first, last string) string {
	if (len(first) == 0 && len(last) == 0) {
		return ""
	}

	if (len(first) == 0) {
		return last
	}

	if (len(last) == 0) {
		return first
	}

	return first + " " + last
}
