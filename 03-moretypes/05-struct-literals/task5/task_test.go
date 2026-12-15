package task5

import "testing"

func TestNewSegment(t *testing.T) {
	got := NewSegment(1, 2, 3, 4)
	want := Segment{A: Point{1, 2}, B: Point{3, 4}}
	if got != want {
		t.Errorf("NewSegment = %v, want %v", got, want)
	}
}

func TestHorizontal(t *testing.T) {
	got := Horizontal(5, 1, 4)
	want := Segment{A: Point{1, 5}, B: Point{4, 5}}
	if got != want {
		t.Errorf("Horizontal = %v, want %v", got, want)
	}
}

func TestVertical(t *testing.T) {
	got := Vertical(2, 1, 6)
	want := Segment{A: Point{2, 1}, B: Point{2, 6}}
	if got != want {
		t.Errorf("Vertical = %v, want %v", got, want)
	}
}

func TestLength(t *testing.T) {
	cases := []struct {
		s    Segment
		want int
	}{
		{Horizontal(0, 1, 5), 4},
		{Vertical(0, 2, 10), 8},
		{Horizontal(3, 5, 1), 4}, // порядок точек не важен
		{Vertical(0, 10, 2), 8},
		{Segment{Point{0, 0}, Point{0, 0}}, 0},
		{Segment{Point{0, 0}, Point{3, 4}}, -1}, // наклонный
	}
	for _, c := range cases {
		if got := Length(c.s); got != c.want {
			t.Errorf("Length(%v) = %d, want %d", c.s, got, c.want)
		}
	}
}
