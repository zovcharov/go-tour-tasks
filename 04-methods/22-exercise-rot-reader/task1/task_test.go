package task1

import (
	"io"
	"strings"
	"testing"
)

func TestRot13(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Hello, World", "Uryyb, Jbeyq"},
		{"abc", "nop"},
		{"nop", "abc"},
		{"", ""},
		{"123 !@#", "123 !@#"}, // не-буквы не меняются
		{"xyz XYZ", "klm KLM"},
	}
	for _, c := range cases {
		got, err := io.ReadAll(NewRot13Reader(strings.NewReader(c.in)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("rot13(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRot13Involution(t *testing.T) {
	// двойное применение возвращает оригинал
	original := "The quick brown fox jumps over the lazy dog"
	once := NewRot13Reader(strings.NewReader(original))
	twice := NewRot13Reader(once)
	got, err := io.ReadAll(twice)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("rot13(rot13(x)) = %q", got)
	}
}

func TestRot13Chunks(t *testing.T) {
	// чтение маленькими порциями тоже работает
	r := NewRot13Reader(strings.NewReader("hello"))
	buf := make([]byte, 2)
	var out []byte
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if string(out) != "uryyb" {
		t.Errorf("по кускам = %q", out)
	}
}
