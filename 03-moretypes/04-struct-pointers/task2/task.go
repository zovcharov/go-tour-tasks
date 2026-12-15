package task2

// Account — банковский счёт.
type Account struct {
	Balance int
}

// Deposit пополняет счёт; возвращает false при amount <= 0 или nil.
func Deposit(a *Account, amount int) bool {
	// TODO
	return false
}

// Withdraw снимает деньги; возвращает false при некорректной сумме или нехватке средств.
func Withdraw(a *Account, amount int) bool {
	// TODO
	return false
}

// Balance возвращает баланс (0 для nil).
func Balance(a *Account) int {
	// TODO
	return -1
}
