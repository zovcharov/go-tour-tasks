package task4

import "testing"

func TestSameID(t *testing.T) {
	if !SameID(UserID(1), UserID(1)) {
		t.Error("UserID(1) == UserID(1) = false")
	}
	if SameID(UserID(1), OrderID(1)) {
		t.Error("UserID(1) == OrderID(1) = true — разные типы!")
	}
	if SameID(UserID(1), UserID(2)) {
		t.Error("UserID(1) == UserID(2) = true")
	}
}

func TestSameNumber(t *testing.T) {
	if !SameNumber(UserID(1), OrderID(1)) {
		t.Error("SameNumber(UserID(1), OrderID(1)) = false")
	}
	if SameNumber(UserID(1), OrderID(2)) {
		t.Error("SameNumber(1, 2) = true")
	}
}

func TestContains(t *testing.T) {
	ids := []ID{UserID(1), UserID(2), OrderID(1)}
	if !Contains(ids, UserID(2)) {
		t.Error("Contains(UserID(2)) = false")
	}
	if Contains(ids, UserID(3)) {
		t.Error("Contains(UserID(3)) = true")
	}
	// OrderID(1) есть, UserID(1) тоже — но OrderID(2) нет
	if Contains(ids, OrderID(2)) {
		t.Error("Contains(OrderID(2)) = true")
	}
	if Contains(nil, UserID(1)) {
		t.Error("Contains(nil) = true")
	}
}
