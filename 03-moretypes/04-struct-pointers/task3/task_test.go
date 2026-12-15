package task3

import "testing"

func TestMove(t *testing.T) {
	p := Point{1, 2}
	Move(&p, 3, -1)
	if p != (Point{4, 1}) {
		t.Errorf("после Move: %v, want {4 1}", p)
	}
}

func TestReset(t *testing.T) {
	p := Point{5, -7}
	Reset(&p)
	if p != (Point{0, 0}) {
		t.Errorf("после Reset: %v", p)
	}
}

func TestSnap(t *testing.T) {
	cases := []struct{ in, want Point }{
		{Point{2, 4}, Point{2, 4}},
		{Point{3, 5}, Point{4, 6}},
		{Point{-3, -5}, Point{-2, -4}},
		{Point{0, 1}, Point{0, 2}},
	}
	for _, c := range cases {
		p := c.in
		Snap(&p)
		if p != c.want {
			t.Errorf("Snap(%v) = %v, want %v", c.in, p, c.want)
		}
	}
}

func TestNilSafety(t *testing.T) {
	Move(nil, 1, 1)
	Reset(nil)
	Snap(nil)
}
