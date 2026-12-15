package task2

import "testing"

func TestSameSliceState(t *testing.T) {
	var nilA []int
	var nilB []int
	cases := []struct {
		name string
		a, b []int
		want bool
	}{
		{"оба nil", nilA, nilB, true},
		{"nil и пустой", nilA, []int{}, false},
		{"пустой и nil", []int{}, nilA, false},
		{"оба пустые", []int{}, []int{}, true},
		{"одинаковые", []int{1, 2}, []int{1, 2}, true},
		{"разные значения", []int{1, 2}, []int{1, 3}, false},
		{"разные длины", []int{1, 2}, []int{1, 2, 3}, false},
		{"nil и непустой", nilA, []int{1}, false},
	}
	for _, c := range cases {
		if got := SameSliceState(c.a, c.b); got != c.want {
			t.Errorf("%s: SameSliceState = %v, want %v", c.name, got, c.want)
		}
	}
}
