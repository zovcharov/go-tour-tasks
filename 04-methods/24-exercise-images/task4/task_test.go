package task4

import (
	"image"
	"image/color"
	"testing"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	original := solid(10, 10, color.RGBA{255, 0, 0, 255})
	data, err := EncodePNG(original)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("EncodePNG вернул пустые данные")
	}
	// PNG-сигнатура
	if data[0] != 0x89 || data[1] != 'P' || data[2] != 'N' || data[3] != 'G' {
		t.Error("данные не являются PNG")
	}
	decoded, err := DecodePNG(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := decoded.Bounds(); got != image.Rect(0, 0, 10, 10) {
		t.Errorf("Bounds после декодирования = %v", got)
	}
	// цвет пикселя сохранился
	r, g, b, _ := decoded.At(5, 5).RGBA()
	if r>>8 != 255 || g>>8 != 0 || b>>8 != 0 {
		t.Errorf("пиксель = (%d, %d, %d)", r>>8, g>>8, b>>8)
	}
}

func TestAverageGray(t *testing.T) {
	white := solid(2, 2, color.RGBA{255, 255, 255, 255})
	if got := AverageGray(white); got != 255 {
		t.Errorf("AverageGray(белый) = %v", got)
	}
	black := solid(2, 2, color.RGBA{0, 0, 0, 255})
	if got := AverageGray(black); got != 0 {
		t.Errorf("AverageGray(чёрный) = %v", got)
	}
	mid := solid(2, 2, color.RGBA{150, 150, 150, 255})
	if got := AverageGray(mid); got != 150 {
		t.Errorf("AverageGray(серый) = %v", got)
	}
}

func TestDominantChannel(t *testing.T) {
	cases := []struct {
		c    color.RGBA
		want string
	}{
		{color.RGBA{255, 0, 0, 255}, "R"},
		{color.RGBA{0, 255, 0, 255}, "G"},
		{color.RGBA{0, 0, 255, 255}, "B"},
		{color.RGBA{100, 50, 10, 255}, "R"},
	}
	for _, c := range cases {
		if got := DominantChannel(solid(3, 3, c.c)); got != c.want {
			t.Errorf("DominantChannel(%v) = %q", c.c, got)
		}
	}
}

func TestDecodeInvalid(t *testing.T) {
	_, err := DecodePNG([]byte("not a png"))
	if err == nil {
		t.Error("DecodePNG(мусор) без ошибки")
	}
}
