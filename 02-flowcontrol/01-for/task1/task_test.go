package task1

import "testing"

func TestSumTo(t *testing.T) {
	cases := []struct{ n, want int }{
		{5, 15},
		{1, 1},
		{0, 0},
		{-3, 0},
		{100, 5050},
		{2, 3},
	}
	for _, c := range cases {
		if got := SumTo(c.n); got != c.want {
			t.Errorf("SumTo(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestSumToFormula(t *testing.T) {
	// сверка с формулой n*(n+1)/2
	for n := 1; n <= 200; n++ {
		want := n * (n + 1) / 2
		if got := SumTo(n); got != want {
			t.Errorf("SumTo(%d) = %d, want %d", n, got, want)
		}
	}
}
