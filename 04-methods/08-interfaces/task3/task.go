package task3

// Validatable — проверяемый объект.
type Validatable interface {
	Valid() bool
}

// Email — адрес почты.
type Email string

// Valid проверяет формат email.
func (e Email) Valid() bool {
	// TODO
	return false
}

// Age — возраст.
type Age int

// Valid проверяет диапазон возраста.
func (a Age) Valid() bool {
	// TODO
	return false
}

// Password — пароль.
type Password string

// Valid проверяет длину пароля.
func (p Password) Valid() bool {
	// TODO
	return false
}

// ValidateAll возвращает true, если все объекты валидны.
func ValidateAll(items []Validatable) bool {
	// TODO
	return false
}

// InvalidItems возвращает невалидные объекты.
func InvalidItems(items []Validatable) []Validatable {
	// TODO
	return nil
}
