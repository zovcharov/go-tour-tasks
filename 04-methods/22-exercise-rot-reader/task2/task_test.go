package task2

import (
	"io"
	"strings"
	"testing"
)

func TestRotN(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"abc", 1, "bcd"},
		{"abc", 13, "nop"},
		{"xyz", 1, "yza"},   // заворот
		{"xyz", 3, "abc"},   // двойной заворот
		{"Hello", 5, "Mjqqt"},
		{"abc", 0, "abc"},   // нулевой сдвиг
		{"abc", 26, "abc"},  // полный круг
		{"a1b2", 1, "b1c2"}, // цифры не меняются
	}
	for _, c := range cases {
		got, err := io.ReadAll(NewRotNReader(strings.NewReader(c.in), c.n))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("rot%d(%q) = %q, want %q", c.n, c.in, got, c.want)
		}
	}
}

func TestRotNRoundTrip(t *testing.T) {
	// сдвиг на n и обратно на 26-n возвращает оригинал
	original := "Secret Message 123"
	encoded := NewRotNReader(strings.NewReader(original), 7)
	decoded := NewRotNReader(encoded, 19) // 26 - 7
	got, err := io.ReadAll(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("round trip = %q", got)
	}
}
