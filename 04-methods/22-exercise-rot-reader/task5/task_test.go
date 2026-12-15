package task5

import (
	"io"
	"strings"
	"testing"
)

func upperB(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - 32
	}
	return b
}

func rot13B(b byte) byte {
	switch {
	case b >= 'a' && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case b >= 'A' && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	}
	return b
}

func digitOnly(b byte) byte {
	if b >= '0' && b <= '9' {
		return b
	}
	return '*'
}

func TestChain(t *testing.T) {
	got, err := io.ReadAll(Chain(strings.NewReader("abc"), upperB, rot13B))
	if err != nil || string(got) != "NOP" {
		t.Errorf("Chain = %q, %v", got, err)
	}
	// порядок имеет значение: сначала цифры->*, потом upper
	got, err = io.ReadAll(Chain(strings.NewReader("a1b2"), digitOnly, upperB))
	if err != nil || string(got) != "*1*2" {
		t.Errorf("Chain порядок = %q", got)
	}
	// без функций — тождественный reader
	got, err = io.ReadAll(Chain(strings.NewReader("xyz")))
	if err != nil || string(got) != "xyz" {
		t.Errorf("Chain() = %q", got)
	}
}

func TestPipeline(t *testing.T) {
	got, err := io.ReadAll(Pipeline(strings.NewReader("abc")))
	if err != nil || string(got) != "NOP" {
		t.Errorf("Pipeline(abc) = %q", got)
	}
	got, err = io.ReadAll(Pipeline(strings.NewReader("Hello, World!")))
	if err != nil || string(got) != "URYYB, JBEYQ!" {
		t.Errorf("Pipeline = %q", got)
	}
}

func TestReverseBytes(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abc", "cba"},
		{"", ""},
		{"a", "a"},
		{"hello world", "dlrow olleh"},
	}
	for _, c := range cases {
		got, err := io.ReadAll(ReverseBytes(strings.NewReader(c.in)))
		if err != nil || string(got) != c.want {
			t.Errorf("ReverseBytes(%q) = %q, %v", c.in, got, err)
		}
	}
}
