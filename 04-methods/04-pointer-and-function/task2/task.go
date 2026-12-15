package task2

// ConvertRubToUsd конвертирует рубли в доллары по курсу.
func ConvertRubToUsd(rub float64, rate float64) float64 {
	// TODO
	return -1
}

// Wallet — кошелёк в рублях.
type Wallet struct {
	Rub float64
}

// ToUsd возвращает сумму в долларах по курсу.
func (w Wallet) ToUsd(rate float64) float64 {
	// TODO
	return -1
}

// Spend тратит amount рублей.
func (w *Wallet) Spend(amount float64) bool {
	// TODO
	return false
}

// CanAfford проверяет, хватает ли средств.
func (w Wallet) CanAfford(amount float64) bool {
	// TODO
	return false
}
