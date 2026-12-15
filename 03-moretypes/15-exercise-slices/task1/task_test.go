package task1

import (
	"reflect"
	"testing"
)

func TestPic(t *testing.T) {
	cases := []struct {
		dx, dy int
		want   [][]uint8
	}{
		{3, 2, [][]uint8{{0, 0, 0}, {0, 1, 2}}},
		{2, 3, [][]uint8{{0, 0}, {0, 1}, {0, 2}}},
		{1, 1, [][]uint8{{0}}},
		{0, 5, [][]uint8{}},
		{5, 0, [][]uint8{}},
		{-1, 3, [][]uint8{}},
	}
	for _, c := range cases {
		if got := Pic(c.dx, c.dy); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Pic(%d, %d) = %v, want %v", c.dx, c.dy, got, c.want)
		}
	}
}

func TestPicValues(t *testing.T) {
	pic := Pic(16, 16)
	if len(pic) != 16 {
		t.Fatalf("Pic(16, 16): строк %d, want 16", len(pic))
	}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if pic[y][x] != uint8(x*y) {
				t.Errorf("pic[%d][%d] = %d, want %d", y, x, pic[y][x], uint8(x*y))
			}
		}
	}
}
