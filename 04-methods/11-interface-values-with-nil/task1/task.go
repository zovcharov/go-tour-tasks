package task1

// Stringer — строковое представление.
type Stringer interface {
	String() string
}

// SafeText — текст с nil-безопасным String.
type SafeText struct {
	s string
}

// NewSafeText создаёт SafeText.
func NewSafeText(s string) *SafeText {
	return &SafeText{s: s}
}

// String возвращает текст (nil -> "<nil>").
func (t *SafeText) String() string {
	// TODO
	return ""
}

// Join склеивает строковые представления через sep.
func Join(parts []Stringer, sep string) string {
	// TODO
	return "x"
}
