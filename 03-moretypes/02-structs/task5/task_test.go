package task5

import "testing"

func TestContains(t *testing.T) {
	c := Circle{0, 0, 5}
	cases := []struct {
		x, y float64
		want bool
	}{
		{0, 0, true},
		{3, 4, true},  // ровно на границе: 9+16=25
		{5, 0, true},  // на границе
		{4, 4, false}, // 16+16=32 > 25
		{-3, -4, true},
		{6, 0, false},
	}
	for _, tc := range cases {
		if got := Contains(c, tc.x, tc.y); got != tc.want {
			t.Errorf("Contains(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestContainsShiftedCenter(t *testing.T) {
	c := Circle{10, 10, 1}
	if !Contains(c, 10, 10) {
		t.Error("центр должен быть внутри")
	}
	if !Contains(c, 11, 10) {
		t.Error("точка на границе должна быть внутри")
	}
	if Contains(c, 12, 10) {
		t.Error("точка за границей должна быть снаружи")
	}
}

func TestContainsZeroRadius(t *testing.T) {
	c := Circle{2, 3, 0}
	if !Contains(c, 2, 3) {
		t.Error("при нулевом радиусе центр принадлежит кругу")
	}
	if Contains(c, 2, 3.001) {
		t.Error("при нулевом радиусе другие точки снаружи")
	}
}
