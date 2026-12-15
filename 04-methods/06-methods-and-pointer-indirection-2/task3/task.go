package task3

// Person — человек.
type Person struct {
	name string
	age  int
}

// NewPerson создаёт человека.
func NewPerson(name string, age int) *Person {
	return &Person{} // TODO
}

// Name возвращает имя.
func (p Person) Name() string {
	// TODO
	return ""
}

// Age возвращает возраст.
func (p Person) Age() int {
	// TODO
	return -1
}

// SetName устанавливает имя.
func (p *Person) SetName(name string) {
	// TODO
}

// SetAge устанавливает возраст (>= 0).
func (p *Person) SetAge(age int) bool {
	// TODO
	return false
}

// Birthday увеличивает возраст на 1.
func (p *Person) Birthday() {
	// TODO
}

// IsAdult возвращает true для 18+.
func (p Person) IsAdult() bool {
	// TODO
	return false
}
