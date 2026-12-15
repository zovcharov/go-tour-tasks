package task3

import (
	"io"
	"strings"
	"testing"
)

func TestAtbash(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abc", "zyx"},
		{"zyx", "abc"},
		{"Hello", "Svool"},
		{"", ""},
		{"a1z", "z1a"},
	}
	for _, c := range cases {
		got, err := io.ReadAll(NewAtbashReader(strings.NewReader(c.in)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("atbash(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestAtbashInvolution(t *testing.T) {
	original := "attack at dawn"
	twice := NewAtbashReader(NewAtbashReader(strings.NewReader(original)))
	got, _ := io.ReadAll(twice)
	if string(got) != original {
		t.Errorf("atbash(atbash(x)) = %q", got)
	}
}

func TestUpper(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "HELLO"},
		{"Hello World", "HELLO WORLD"},
		{"123", "123"},
		{"", ""},
	}
	for _, c := range cases {
		got, err := io.ReadAll(NewUpperReader(strings.NewReader(c.in)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("upper(%q) = %q", c.in, got)
		}
	}
}

func TestComposition(t *testing.T) {
	// upper(atbash(x)) — композиция reader'ов
	r := NewUpperReader(NewAtbashReader(strings.NewReader("abc")))
	got, _ := io.ReadAll(r)
	if string(got) != "ZYX" {
		t.Errorf("upper(atbash(abc)) = %q", got)
	}
}
