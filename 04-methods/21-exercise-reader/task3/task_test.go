package task3

import (
	"io"
	"strings"
	"testing"
)

func TestCountingReader(t *testing.T) {
	cr := &CountingReader{R: strings.NewReader("hello, world")}
	got, err := io.ReadAll(cr)
	if err != nil || string(got) != "hello, world" {
		t.Errorf("ReadAll = %q, %v", got, err)
	}
	if cr.N != 12 {
		t.Errorf("N = %d, want 12", cr.N)
	}
}

func TestCountingReaderPartial(t *testing.T) {
	cr := &CountingReader{R: strings.NewReader("abcdef")}
	buf := make([]byte, 2)
	cr.Read(buf)
	cr.Read(buf)
	if cr.N != 4 {
		t.Errorf("N = %d, want 4", cr.N)
	}
}

func TestLimitReader(t *testing.T) {
	lr := &LimitReader{R: strings.NewReader("hello, world"), Max: 5}
	got, err := io.ReadAll(lr)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Errorf("прочитано %q, want hello", got)
	}
}

func TestLimitReaderExact(t *testing.T) {
	lr := &LimitReader{R: strings.NewReader("abc"), Max: 3}
	got, _ := io.ReadAll(lr)
	if string(got) != "abc" {
		t.Errorf("прочитано %q", got)
	}
	// после лимита — EOF
	buf := make([]byte, 1)
	n, err := lr.Read(buf)
	if n != 0 || err != io.EOF {
		t.Errorf("после лимита = (%d, %v)", n, err)
	}
}

func TestLimitReaderZero(t *testing.T) {
	lr := &LimitReader{R: strings.NewReader("abc"), Max: 0}
	got, _ := io.ReadAll(lr)
	if len(got) != 0 {
		t.Errorf("Max=0: %q", got)
	}
}

func TestCombined(t *testing.T) {
	// обёртки комбинируются
	cr := &CountingReader{R: &LimitReader{R: strings.NewReader("hello, world"), Max: 5}}
	got, _ := io.ReadAll(cr)
	if string(got) != "hello" || cr.N != 5 {
		t.Errorf("комбинация: %q, N=%d", got, cr.N)
	}
}
