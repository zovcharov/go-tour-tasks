package task4

import "testing"

func double(x int) int { return x * 2 }
func inc(x int) int    { return x + 1 }
func neg(x int) int    { return -x }

func TestCompose(t *testing.T) {
	cases := []struct {
		f, g func(int) int
		x    int
		want int
	}{
		{double, inc, 3, 8}, // double(inc(3)) = double(4) = 8
		{inc, double, 3, 7}, // inc(double(3)) = 7
		{neg, double, 2, -4},
		{double, double, 2, 8},
	}
	for _, c := range cases {
		if got := Compose(c.f, c.g)(c.x); got != c.want {
			t.Errorf("Compose(%d, %d) = %d, want %d", c.x, c.want, got, c.want)
		}
	}
}

func TestPipe(t *testing.T) {
	// Pipe(inc, double): сначала +1, потом *2
	if got := Pipe(inc, double)(3); got != 8 {
		t.Errorf("Pipe(inc, double)(3) = %d, want 8", got)
	}
	// Pipe(double, inc): сначала *2, потом +1
	if got := Pipe(double, inc)(3); got != 7 {
		t.Errorf("Pipe(double, inc)(3) = %d, want 7", got)
	}
	// три функции
	if got := Pipe(inc, double, neg)(2); got != -6 { // (2+1)*2 -> 6 -> -6
		t.Errorf("Pipe(3 fns)(2) = %d, want -6", got)
	}
}

func TestPipeEmpty(t *testing.T) {
	// пустой Pipe — тождественная функция
	if got := Pipe()(42); got != 42 {
		t.Errorf("Pipe()(42) = %d, want 42", got)
	}
	// одна функция
	if got := Pipe(double)(5); got != 10 {
		t.Errorf("Pipe(double)(5) = %d, want 10", got)
	}
}
