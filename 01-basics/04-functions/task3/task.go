package task3

// IsLeapYear возвращает true, если год високосный.
func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}
