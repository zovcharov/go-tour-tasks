package task1

// Stringer — строковое представление.
type Stringer interface {
	String() string
}

// Name — имя.
type Name string

// String возвращает имя.
func (n Name) String() string {
	// TODO
	return ""
}

// Number — число.
type Number int

// String возвращает число строкой.
func (n Number) String() string {
	// TODO
	return ""
}

// TypeAndValue возвращает "тип: значение", например "task1.Name: alice".
func TypeAndValue(s Stringer) string {
	// TODO: fmt.Sprintf("%T: %s", s, s.String())
	return ""
}

// CallString вызывает String через интерфейс.
func CallString(s Stringer) string {
	// TODO
	return ""
}

// SameDynamicType сравнивает динамические типы.
func SameDynamicType(a, b Stringer) bool {
	// TODO
	return false
}
