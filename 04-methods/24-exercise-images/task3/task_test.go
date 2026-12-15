package task3

import (
	"image"
	"image/color"
	"testing"
)

func gray(img image.Image, x, y int) uint8 {
	return img.At(x, y).(color.Gray).Y
}

func TestCheckerPattern(t *testing.T) {
	c := Checker{Width: 4, Height: 4, CellSize: 1}
	// (0,0) белый, (1,0) чёрный, (0,1) чёрный, (1,1) белый
	if got := gray(c, 0, 0); got != 255 {
		t.Errorf("At(0,0) = %d, want 255", got)
	}
	if got := gray(c, 1, 0); got != 0 {
		t.Errorf("At(1,0) = %d, want 0", got)
	}
	if got := gray(c, 0, 1); got != 0 {
		t.Errorf("At(0,1) = %d, want 0", got)
	}
	if got := gray(c, 1, 1); got != 255 {
		t.Errorf("At(1,1) = %d, want 255", got)
	}
}

func TestCheckerCells(t *testing.T) {
	c := Checker{Width: 8, Height: 8, CellSize: 4}
	// вся первая клетка 4x4 белая
	for x := 0; x < 4; x++ {
		for y := 0; y < 4; y++ {
			if got := gray(c, x, y); got != 255 {
				t.Fatalf("клетка (0,0): At(%d,%d) = %d", x, y, got)
			}
		}
	}
	// клетка (1,0) чёрная
	if got := gray(c, 4, 0); got != 0 {
		t.Errorf("клетка (1,0): %d", got)
	}
	// клетка (1,1) белая
	if got := gray(c, 4, 4); got != 255 {
		t.Errorf("клетка (1,1): %d", got)
	}
}

func TestCountBlackWhite(t *testing.T) {
	c := Checker{Width: 4, Height: 4, CellSize: 1}
	black := CountBlack(c)
	white := CountWhite(c)
	if black != 8 || white != 8 {
		t.Errorf("black=%d white=%d, want 8/8", black, white)
	}
	if black+white != 16 {
		t.Error("сумма != площади")
	}
}

func TestZeroCellSize(t *testing.T) {
	c := Checker{Width: 2, Height: 2, CellSize: 0}
	// CellSize <= 0 -> 1
	if got := gray(c, 0, 0); got != 255 {
		t.Errorf("At(0,0) = %d", got)
	}
	if got := gray(c, 1, 0); got != 0 {
		t.Errorf("At(1,0) = %d", got)
	}
}
