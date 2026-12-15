package task3

import (
	"reflect"
	"testing"
)

func TestIterator(t *testing.T) {
	it := NewIterator([]int{10, 20, 30})
	var got []int
	for it.Next() {
		got = append(got, it.Value())
	}
	if !reflect.DeepEqual(got, []int{10, 20, 30}) {
		t.Errorf("итерация = %v", got)
	}
	// после конца Next снова false
	if it.Next() {
		t.Error("Next после конца = true")
	}
	if it.Value() != 0 {
		t.Errorf("Value после конца = %d", it.Value())
	}
}

func TestCollect(t *testing.T) {
	if got := Collect(NewIterator([]int{1, 2, 3})); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("Collect = %v", got)
	}
	if got := Collect(NewIterator(nil)); len(got) != 0 {
		t.Errorf("Collect пустого = %v", got)
	}
}

func TestNilIterator(t *testing.T) {
	var it *SliceIterator
	// вызовы на nil — без паники
	if it.Next() {
		t.Error("nil.Next() = true")
	}
	if it.Value() != 0 {
		t.Errorf("nil.Value() = %d", it.Value())
	}
	// через интерфейс с nil внутри
	var iface Iterator = it
	if got := Collect(iface); len(got) != 0 {
		t.Errorf("Collect(nil iterator) = %v", got)
	}
}
