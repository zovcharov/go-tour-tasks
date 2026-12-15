package task4

import "testing"

func TestIdentity(t *testing.T) {
	want := [2][2]int{{1, 0}, {0, 1}}
	if got := Identity(); got != want {
		t.Errorf("Identity() = %v, want %v", got, want)
	}
}

func TestDiagonalSum(t *testing.T) {
	cases := []struct {
		m    [2][2]int
		want int
	}{
		{[2][2]int{{1, 2}, {3, 4}}, 5},
		{[2][2]int{{0, 0}, {0, 0}}, 0},
		{[2][2]int{{-1, 5}, {7, -2}}, -3},
	}
	for _, c := range cases {
		if got := DiagonalSum(c.m); got != c.want {
			t.Errorf("DiagonalSum(%v) = %d, want %d", c.m, got, c.want)
		}
	}
}

func TestAdd(t *testing.T) {
	a := [2][2]int{{1, 2}, {3, 4}}
	b := [2][2]int{{5, 6}, {7, 8}}
	want := [2][2]int{{6, 8}, {10, 12}}
	if got := Add(a, b); got != want {
		t.Errorf("Add = %v, want %v", got, want)
	}
	// сложение с нулевой матрицей
	zero := [2][2]int{}
	if got := Add(a, zero); got != a {
		t.Errorf("Add(a, zero) = %v, want %v", got, a)
	}
}
