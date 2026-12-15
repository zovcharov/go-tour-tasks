package task4

// ID — идентификатор.
type ID interface {
	ID() int
}

// UserID — идентификатор пользователя.
type UserID int

// ID возвращает числовой id.
func (u UserID) ID() int {
	// TODO
	return -1
}

// OrderID — идентификатор заказа.
type OrderID int

// ID возвращает числовой id.
func (o OrderID) ID() int {
	// TODO
	return -1
}

// SameID сравнивает интерфейсы напрямую (тип + значение).
func SameID(a, b ID) bool {
	// TODO
	return false
}

// SameNumber сравнивает по результату метода ID().
func SameNumber(a, b ID) bool {
	// TODO
	return false
}

// Contains проверяет наличие id в срезе (через ==).
func Contains(ids []ID, target ID) bool {
	// TODO
	return false
}
