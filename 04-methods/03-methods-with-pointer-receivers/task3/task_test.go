package task3

import (
	"reflect"
	"testing"
)

func TestListBasics(t *testing.T) {
	l := NewList()
	if l.Len() != 0 || l.Sum() != 0 {
		t.Error("новый список не пуст")
	}
	l.Add(1)
	l.Add(2)
	l.AddAll(3, 4, 5)
	if l.Len() != 5 {
		t.Errorf("Len = %d", l.Len())
	}
	if l.Sum() != 15 {
		t.Errorf("Sum = %d", l.Sum())
	}
	if !reflect.DeepEqual(l.Items(), []int{1, 2, 3, 4, 5}) {
		t.Errorf("Items = %v", l.Items())
	}
}

func TestRemoveAt(t *testing.T) {
	l := NewList()
	l.AddAll(1, 2, 3, 4)
	if !l.RemoveAt(1) {
		t.Error("RemoveAt(1) = false")
	}
	if !reflect.DeepEqual(l.Items(), []int{1, 3, 4}) {
		t.Errorf("после RemoveAt: %v", l.Items())
	}
	if l.RemoveAt(10) || l.RemoveAt(-1) {
		t.Error("RemoveAt вне границ = true")
	}
	if l.Len() != 3 {
		t.Errorf("Len = %d", l.Len())
	}
}

func TestItemsIsCopy(t *testing.T) {
	l := NewList()
	l.AddAll(1, 2, 3)
	items := l.Items()
	if len(items) != 3 {
		t.Fatalf("Items = %v, want 3 элемента", items)
	}
	items[0] = 999
	if l.Items()[0] != 1 {
		t.Error("Items вернул не копию — список изменился")
	}
}
