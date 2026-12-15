package task2

import "testing"

func TestDeposit(t *testing.T) {
	a := Account{100}
	if !Deposit(&a, 50) || a.Balance != 150 {
		t.Errorf("Deposit(50): balance = %d", a.Balance)
	}
	if Deposit(&a, 0) || a.Balance != 150 {
		t.Errorf("Deposit(0) должен быть отклонён: balance = %d", a.Balance)
	}
	if Deposit(&a, -10) || a.Balance != 150 {
		t.Errorf("Deposit(-10) должен быть отклонён: balance = %d", a.Balance)
	}
}

func TestWithdraw(t *testing.T) {
	a := Account{100}
	if !Withdraw(&a, 30) || a.Balance != 70 {
		t.Errorf("Withdraw(30): balance = %d", a.Balance)
	}
	if Withdraw(&a, 100) || a.Balance != 70 {
		t.Errorf("Withdraw(100) при балансе 70 должен быть отклонён: balance = %d", a.Balance)
	}
	if Withdraw(&a, 0) || a.Balance != 70 {
		t.Errorf("Withdraw(0) должен быть отклонён: balance = %d", a.Balance)
	}
	if !Withdraw(&a, 70) || a.Balance != 0 {
		t.Errorf("Withdraw(70) до нуля: balance = %d", a.Balance)
	}
}

func TestBalance(t *testing.T) {
	a := Account{42}
	if got := Balance(&a); got != 42 {
		t.Errorf("Balance = %d, want 42", got)
	}
	if got := Balance(nil); got != 0 {
		t.Errorf("Balance(nil) = %d, want 0", got)
	}
}

func TestNilSafety(t *testing.T) {
	if Deposit(nil, 10) {
		t.Error("Deposit(nil, 10) должен вернуть false")
	}
	if Withdraw(nil, 10) {
		t.Error("Withdraw(nil, 10) должен вернуть false")
	}
}
