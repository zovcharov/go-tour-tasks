package task5

// Grade переводит балл (0-100) в оценку A/B/C/D/F, вне диапазона — "?".
func Grade(score int) string {
	if score > 100 || score < 0 {
		return "?"
	}

	if score >= 90 {
		return "A"
	}

	if score >= 80 {
		return "B"
	}

	if score >= 70 {
		return "C"
	}

	if score >= 60 {
		return "D"
	}

	return "F"
}
