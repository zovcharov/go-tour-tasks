package task1

import (
	"reflect"
	"testing"
)

func TestZeros2D(t *testing.T) {
	got := Zeros2D(2, 3)
	want := [][]int{{0, 0, 0}, {0, 0, 0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Zeros2D(2, 3) = %v, want %v", got, want)
	}
	if len(Zeros2D(0, 5)) != 0 {
		t.Error("Zeros2D(0, 5) должен быть пустым")
	}
	if len(Zeros2D(3, 0)) != 0 {
		t.Error("Zeros2D(3, 0) должен быть пустым")
	}
	// строки независимы
	m := Zeros2D(2, 2)
	if len(m) != 2 || len(m[0]) != 2 || len(m[1]) != 2 {
		t.Fatalf("Zeros2D(2, 2) имеет неверную форму: %v", m)
	}
	m[0][0] = 9
	if m[1][0] != 0 {
		t.Error("строки матрицы делят память")
	}
}

func TestRow(t *testing.T) {
	m := [][]int{{1, 2}, {3, 4}, {5, 6}}
	if got := Row(m, 1); !reflect.DeepEqual(got, []int{3, 4}) {
		t.Errorf("Row(1) = %v", got)
	}
	if got := Row(m, 3); got != nil {
		t.Errorf("Row(3) = %v, want nil", got)
	}
	if got := Row(m, -1); got != nil {
		t.Errorf("Row(-1) = %v, want nil", got)
	}
	if got := Row(nil, 0); got != nil {
		t.Errorf("Row(nil, 0) = %v, want nil", got)
	}
}

func TestCol(t *testing.T) {
	m := [][]int{{1, 2, 3}, {4, 5, 6}}
	if got := Col(m, 0); !reflect.DeepEqual(got, []int{1, 4}) {
		t.Errorf("Col(0) = %v", got)
	}
	if got := Col(m, 2); !reflect.DeepEqual(got, []int{3, 6}) {
		t.Errorf("Col(2) = %v", got)
	}
	if got := Col(m, 3); got != nil {
		t.Errorf("Col(3) = %v, want nil", got)
	}
	ragged := [][]int{{1, 2, 3}, {4}}
	if got := Col(ragged, 1); got != nil {
		t.Errorf("Col(ragged, 1) = %v, want nil", got)
	}
	if got := Col(nil, 0); got != nil {
		t.Errorf("Col(nil, 0) = %v, want nil", got)
	}
}
