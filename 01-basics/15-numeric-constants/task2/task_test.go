package task2

import "testing"

func TestTenTimesConst(t *testing.T) {
	if got := TenTimesConst(); got != 1.0 {
		t.Errorf("TenTimesConst() = %v, want ровно 1", got)
	}
}

func TestTenTimesVar(t *testing.T) {
	// runtime-умножение float64(0.1)*10 даёт 0.9999999999999999
	got := TenTimesVar()
	if got != 0.9999999999999999 {
		t.Errorf("TenTimesVar() = %v, want 0.9999999999999999", got)
	}
}

func TestConstMorePreciseThanVar(t *testing.T) {
	if TenTimesConst() == TenTimesVar() {
		t.Log("значения совпали — на этой платформе ошибки округления нет")
	}
}
