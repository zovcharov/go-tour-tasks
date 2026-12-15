package task4

import (
	"io"
	"strings"
	"testing"
)

func rot13(b byte) byte {
	switch {
	case b >= 'a' && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case b >= 'A' && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	}
	return b
}

func TestRot13String(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "uryyb"},
		{"Hello, World", "Uryyb, Jbeyq"},
		{"", ""},
		{"abc", "nop"},
	}
	for _, c := range cases {
		if got := Rot13String(c.in); got != c.want {
			t.Errorf("Rot13String(%q) = %q", c.in, got)
		}
	}
	// инволюция
	if got := Rot13String(Rot13String("secret")); got != "secret" {
		t.Errorf("двойной ROT13 = %q", got)
	}
}

func TestTransform(t *testing.T) {
	// верхний регистр через Transform
	upper := func(b byte) byte {
		if b >= 'a' && b <= 'z' {
			return b - 32
		}
		return b
	}
	got, err := io.ReadAll(Transform(strings.NewReader("hello"), upper))
	if err != nil || string(got) != "HELLO" {
		t.Errorf("Transform(upper) = %q, %v", got, err)
	}
	// ROT13 через Transform
	got, err = io.ReadAll(Transform(strings.NewReader("abc"), rot13))
	if err != nil || string(got) != "nop" {
		t.Errorf("Transform(rot13) = %q, %v", got, err)
	}
}

func TestTransformString(t *testing.T) {
	upper := func(b byte) byte {
		if b >= 'a' && b <= 'z' {
			return b - 32
		}
		return b
	}
	if got := TransformString("go", upper); got != "GO" {
		t.Errorf("TransformString = %q", got)
	}
	if got := TransformString("", upper); got != "" {
		t.Errorf("TransformString(пустая) = %q", got)
	}
	if got := TransformString("abc", rot13); got != "nop" {
		t.Errorf("TransformString(rot13) = %q", got)
	}
}
