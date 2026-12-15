package task4

import (
	"io"
	"testing"
)

func TestRepeatReader(t *testing.T) {
	got, err := io.ReadAll(NewRepeatReader('x', 5))
	if err != nil || string(got) != "xxxxx" {
		t.Errorf("RepeatReader = %q, %v", got, err)
	}
	got, err = io.ReadAll(NewRepeatReader('a', 0))
	if err != nil || len(got) != 0 {
		t.Errorf("RepeatReader(0) = %q, %v", got, err)
	}
	got, err = io.ReadAll(NewRepeatReader('z', 3))
	if err != nil || string(got) != "zzz" {
		t.Errorf("RepeatReader = %q", got)
	}
}

func TestCycleReader(t *testing.T) {
	r := NewCycleReader([]byte("ab"))
	buf := make([]byte, 7)
	n, err := r.Read(buf)
	if n != 7 || err != nil {
		t.Fatalf("Read = (%d, %v)", n, err)
	}
	if string(buf) != "abababa" {
		t.Errorf("cycle = %q, want abababa", buf)
	}
	// продолжает с места остановки
	n, err = r.Read(buf[:1])
	if n != 1 || buf[0] != 'b' {
		t.Errorf("продолжение = (%d, %q)", n, buf[0])
	}
}

func TestCycleReaderEmpty(t *testing.T) {
	r := NewCycleReader(nil)
	buf := make([]byte, 4)
	n, err := r.Read(buf)
	if n != 0 || err != io.EOF {
		t.Errorf("пустой cycle = (%d, %v), want (0, EOF)", n, err)
	}
}

func TestCycleWithLimit(t *testing.T) {
	got, err := io.ReadAll(io.LimitReader(NewCycleReader([]byte{1, 2, 3}), 8))
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{1, 2, 3, 1, 2, 3, 1, 2}
	if len(got) != 8 {
		t.Fatalf("len = %d", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}
