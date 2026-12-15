package task4

// Date — календарная дата.
type Date struct {
	Year, Month, Day int
}

// String возвращает "2024-01-15".
func (d Date) String() string {
	// TODO
	return ""
}

// IsValid проверяет корректность даты.
func (d Date) IsValid() bool {
	// TODO
	return false
}

// DaysInMonth возвращает число дней в месяце.
func (d Date) DaysInMonth() int {
	// TODO
	return -1
}

// AddDays сдвигает день с зажимом в границы месяца.
func (d Date) AddDays(n int) Date {
	// TODO
	return Date{}
}
