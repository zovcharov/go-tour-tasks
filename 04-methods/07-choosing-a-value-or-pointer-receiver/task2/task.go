package task2

// Money — денежная сумма.
type Money struct {
	amount   int
	currency string
}

// NewMoney создаёт сумму (отрицательная -> 0).
func NewMoney(amount int, currency string) Money {
	// TODO
	return Money{}
}

// Amount возвращает сумму.
func (m Money) Amount() int {
	// TODO
	return -1
}

// Currency возвращает валюту.
func (m Money) Currency() string {
	// TODO
	return ""
}

// Add складывает суммы одной валюты.
func (m Money) Add(other Money) (Money, bool) {
	// TODO
	return Money{}, false
}

// Sub вычитает суммы одной валюты (результат не ниже нуля).
func (m Money) Sub(other Money) (Money, bool) {
	// TODO
	return Money{}, false
}

// Mul умножает сумму на k.
func (m Money) Mul(k int) Money {
	// TODO
	return Money{}
}

// IsZero возвращает true для нулевой суммы.
func (m Money) IsZero() bool {
	// TODO
	return false
}
