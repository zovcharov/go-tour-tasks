package task5

import (
	"reflect"
	"testing"
)

func TestTree(t *testing.T) {
	root := NewTree(5)
	root.Insert(3)
	root.Insert(7)
	root.Insert(1)
	root.Insert(4)

	if got := root.Size(); got != 5 {
		t.Errorf("Size = %d, want 5", got)
	}
	if got := root.Sum(); got != 20 {
		t.Errorf("Sum = %d, want 20", got)
	}
	if !root.Contains(4) || root.Contains(10) {
		t.Error("Contains работает неверно")
	}
	if got := root.Inorder(); !reflect.DeepEqual(got, []int{1, 3, 4, 5, 7}) {
		t.Errorf("Inorder = %v", got)
	}
}

func TestNilTree(t *testing.T) {
	var tr *Tree
	tr.Insert(1) // no-op
	if tr.Contains(1) {
		t.Error("nil.Contains = true")
	}
	if tr.Size() != 0 || tr.Sum() != 0 {
		t.Error("nil.Size/Sum != 0")
	}
	if tr.Inorder() != nil {
		t.Error("nil.Inorder != nil")
	}
}

func TestSingleNode(t *testing.T) {
	root := NewTree(42)
	if root.Size() != 1 || root.Sum() != 42 || !root.Contains(42) {
		t.Error("одиночный узел")
	}
	if got := root.Inorder(); !reflect.DeepEqual(got, []int{42}) {
		t.Errorf("Inorder = %v", got)
	}
}
