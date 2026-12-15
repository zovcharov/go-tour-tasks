package task1

import (
	"io"
	"testing"
)

func TestMyReader(t *testing.T) {
	got, err := io.ReadAll(io.LimitReader(MyReader{}, 10))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "AAAAAAAAAA" {
		t.Errorf("прочитано %q, want AAAAAAAAAA", got)
	}
}

func TestReadDirect(t *testing.T) {
	buf := make([]byte, 5)
	n, err := MyReader{}.Read(buf)
	if err != nil || n != 5 {
		t.Errorf("Read = (%d, %v)", n, err)
	}
	for i, b := range buf {
		if b != 'A' {
			t.Errorf("buf[%d] = %q", i, b)
		}
	}
}

func TestReadEmptyBuffer(t *testing.T) {
	n, err := MyReader{}.Read([]byte{})
	if n != 0 || err != nil {
		t.Errorf("Read(пустой буфер) = (%d, %v)", n, err)
	}
}

func TestNeverEOF(t *testing.T) {
	buf := make([]byte, 1024)
	for i := 0; i < 100; i++ {
		_, err := MyReader{}.Read(buf)
		if err == io.EOF {
			t.Fatal("MyReader вернул EOF — поток должен быть бесконечным")
		}
	}
}
