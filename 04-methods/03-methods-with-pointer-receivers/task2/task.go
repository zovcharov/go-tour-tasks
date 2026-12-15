package task2

// Account — банковский счёт.
type Account struct {
	Balance int
}

// Deposit пополняет счёт.
func (a *Account) Deposit(amount int) bool {
	// TODO
	return false
}

// Withdraw снимает деньги.
func (a *Account) Withdraw(amount int) bool {
	// TODO
	return false
}

// GetBalance возвращает баланс.
func (a Account) GetBalance() int {
	// TODO
	return -1
}

// TransferTo переводит amount на другой счёт.
func (a *Account) TransferTo(to *Account, amount int) bool {
	// TODO
	return false
}
