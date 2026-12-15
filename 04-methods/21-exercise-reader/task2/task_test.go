package task2

import (
	"io"
	"testing"
)

func TestReadAll(t *testing.T) {
	cases := []string{"hello, world", "", "a", "много байт"}
	for _, s := range cases {
		got, err := io.ReadAll(NewStringReader(s))
		if err != nil {
			t.Fatalf("ReadAll(%q): %v", s, err)
		}
		if string(got) != s {
			t.Errorf("ReadAll = %q, want %q", got, s)
		}
	}
}

func TestReadInChunks(t *testing.T) {
	r := NewStringReader("abcdef")
	buf := make([]byte, 4)
	n, err := r.Read(buf)
	if n != 4 || err != nil || string(buf[:n]) != "abcd" {
		t.Errorf("первая порция = (%d, %v, %q)", n, err, buf[:n])
	}
	n, err = r.Read(buf)
	if n != 2 || err != nil || string(buf[:n]) != "ef" {
		t.Errorf("вторая порция = (%d, %v, %q)", n, err, buf[:n])
	}
	n, err = r.Read(buf)
	if n != 0 || err != io.EOF {
		t.Errorf("после конца = (%d, %v), want (0, EOF)", n, err)
	}
}

func TestEmptyString(t *testing.T) {
	r := NewStringReader("")
	buf := make([]byte, 1)
	n, err := r.Read(buf)
	if n != 0 || err != io.EOF {
		t.Errorf("пустая строка = (%d, %v)", n, err)
	}
}

func TestZeroBuffer(t *testing.T) {
	r := NewStringReader("abc")
	n, err := r.Read([]byte{})
	if n != 0 || err != nil {
		t.Errorf("Read(пустой буфер) = (%d, %v), want (0, nil)", n, err)
	}
}
