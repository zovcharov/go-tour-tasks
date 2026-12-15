package task2

import "testing"

func TestDepositWithdraw(t *testing.T) {
	a := Account{Balance: 100}
	if !a.Deposit(50) || a.GetBalance() != 150 {
		t.Errorf("Deposit: %d", a.GetBalance())
	}
	if a.Deposit(0) || a.Deposit(-5) {
		t.Error("Deposit(0/-5) должен отклоняться")
	}
	if !a.Withdraw(30) || a.GetBalance() != 120 {
		t.Errorf("Withdraw: %d", a.GetBalance())
	}
	if a.Withdraw(200) {
		t.Error("Withdraw больше баланса прошёл")
	}
	if a.GetBalance() != 120 {
		t.Errorf("баланс изменился при неудачном Withdraw: %d", a.GetBalance())
	}
}

func TestTransferTo(t *testing.T) {
	a := Account{Balance: 100}
	b := Account{Balance: 10}
	if !a.TransferTo(&b, 40) {
		t.Fatal("TransferTo вернул false")
	}
	if a.GetBalance() != 60 || b.GetBalance() != 50 {
		t.Errorf("после перевода: a=%d b=%d", a.GetBalance(), b.GetBalance())
	}
	// неудачный перевод — ничего не меняется
	if a.TransferTo(&b, 1000) {
		t.Error("TransferTo больше баланса прошёл")
	}
	if a.GetBalance() != 60 || b.GetBalance() != 50 {
		t.Errorf("балансы изменились при неудаче: a=%d b=%d", a.GetBalance(), b.GetBalance())
	}
	// невалидная сумма
	if a.TransferTo(&b, 0) || a.TransferTo(&b, -10) {
		t.Error("TransferTo(0/-10) прошёл")
	}
}
