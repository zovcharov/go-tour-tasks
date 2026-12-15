package task5

import "testing"

func TestTicketPrice(t *testing.T) {
	cases := []struct{ age, want int }{
		{-1, -1},
		{0, 0},
		{5, 0},
		{6, 100},
		{17, 100},
		{18, 200},
		{64, 200},
		{65, 120},
		{120, 120},
	}
	for _, c := range cases {
		if got := TicketPrice(c.age); got != c.want {
			t.Errorf("TicketPrice(%d) = %d, want %d", c.age, got, c.want)
		}
	}
}
