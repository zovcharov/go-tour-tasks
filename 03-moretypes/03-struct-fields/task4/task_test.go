package task4

import "testing"

func TestGrayscale(t *testing.T) {
	cases := []struct {
		c    RGB
		want uint8
	}{
		{RGB{0, 0, 0}, 0},
		{RGB{255, 255, 255}, 255},
		{RGB{255, 0, 0}, 85},
		{RGB{10, 20, 30}, 20},
	}
	for _, c := range cases {
		if got := Grayscale(c.c); got != c.want {
			t.Errorf("Grayscale(%v) = %d, want %d", c.c, got, c.want)
		}
	}
}

func TestInvert(t *testing.T) {
	cases := []struct{ c, want RGB }{
		{RGB{0, 0, 0}, RGB{255, 255, 255}},
		{RGB{255, 255, 255}, RGB{0, 0, 0}},
		{RGB{10, 128, 255}, RGB{245, 127, 0}},
	}
	for _, c := range cases {
		if got := Invert(c.c); got != c.want {
			t.Errorf("Invert(%v) = %v, want %v", c.c, got, c.want)
		}
	}
}

func TestInvertTwice(t *testing.T) {
	c := RGB{12, 34, 56}
	if got := Invert(Invert(c)); got != c {
		t.Errorf("Invert(Invert(%v)) = %v", c, got)
	}
}

func TestMix(t *testing.T) {
	cases := []struct{ a, b, want RGB }{
		{RGB{0, 0, 0}, RGB{255, 255, 255}, RGB{127, 127, 127}},
		{RGB{10, 20, 30}, RGB{10, 20, 30}, RGB{10, 20, 30}},
		{RGB{0, 0, 0}, RGB{0, 0, 0}, RGB{0, 0, 0}},
	}
	for _, c := range cases {
		if got := Mix(c.a, c.b); got != c.want {
			t.Errorf("Mix(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
