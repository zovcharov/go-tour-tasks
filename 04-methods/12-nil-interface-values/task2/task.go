package task2

// Valuer — источник числа.
type Valuer interface {
	Value() int
}

// Box — коробка с числом.
type Box struct {
	v int
}

// NewBox создаёт коробку.
func NewBox(v int) *Box {
	return &Box{v: v}
}

// Value возвращает число (0 для nil).
func (b *Box) Value() int {
	// TODO
	return -1
}

// Diagnose определяет состояние интерфейса.
func Diagnose(v Valuer) string {
	// TODO
	return ""
}

// Describe возвращает описание содержимого.
func Describe(v Valuer) string {
	// TODO: fmt.Sprintf для значения
	return ""
}
