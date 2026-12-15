package task5

// Date — календарная дата.
type Date struct {
	Year  int
	Month int
	Day   int
}

// IsLeap возвращает true для високосного года.
func IsLeap(year int) bool {
	// TODO
	return false
}

// DaysInMonth возвращает число дней в месяце (0 для невалидного месяца).
func DaysInMonth(year, month int) int {
	// TODO: switch по месяцам; февраль зависит от IsLeap
	return -1
}

// IsValidDate проверяет корректность даты.
func IsValidDate(d Date) bool {
	// TODO
	return false
}
