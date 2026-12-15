package task2

import "testing"

func TestReverse3(t *testing.T) {
	cases := []struct{ in, want [3]int }{
		{[3]int{1, 2, 3}, [3]int{3, 2, 1}},
		{[3]int{0, 0, 0}, [3]int{0, 0, 0}},
		{[3]int{-1, 0, 1}, [3]int{1, 0, -1}},
	}
	for _, c := range cases {
		if got := Reverse3(c.in); got != c.want {
			t.Errorf("Reverse3(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestReverse3DoesNotMutate(t *testing.T) {
	a := [3]int{1, 2, 3}
	_ = Reverse3(a)
	if a != [3]int{1, 2, 3} {
		t.Errorf("исходный массив изменился: %v", a)
	}
}

func TestDouble3(t *testing.T) {
	cases := []struct{ in, want [3]int }{
		{[3]int{1, 2, 3}, [3]int{2, 4, 6}},
		{[3]int{0, -1, 5}, [3]int{0, -2, 10}},
	}
	for _, c := range cases {
		if got := Double3(c.in); got != c.want {
			t.Errorf("Double3(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
