package task5

// NewInt возвращает указатель на новую переменную со значением x.
func NewInt(x int) *int {
	// TODO: return &x — Go разрешает вернуть адрес локальной переменной
	return new(int)
}

// Clone возвращает указатель на копию *p; Clone(nil) == nil.
func Clone(p *int) *int {
	// TODO
	return nil
}
