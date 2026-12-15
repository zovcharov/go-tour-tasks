package task5

import (
	"strings"
	"testing"
)

func TestSumNumbers(t *testing.T) {
	cases := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"1 2 3", 6, false},
		{"10 stop 100", 10, false},
		{"", 0, false},
		{"stop", 0, false},
		{"-5 5", 0, false},
		{"1 two 3", 0, true},
		{"1.5 2", 0, true},
	}
	for _, c := range cases {
		got, err := SumNumbers(strings.NewReader(c.in))
		if c.wantErr {
			if err == nil {
				t.Errorf("SumNumbers(%q) без ошибки", c.in)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("SumNumbers(%q) = (%d, %v), want (%d, nil)", c.in, got, err, c.want)
		}
	}
}

func TestReadKeyValue(t *testing.T) {
	kv, err := ReadKeyValue(strings.NewReader("a=1\nb=2\n\nlong key=value with spaces\n"))
	if err != nil {
		t.Fatal(err)
	}
	if kv["a"] != "1" || kv["b"] != "2" || kv["long key"] != "value with spaces" {
		t.Errorf("kv = %v", kv)
	}
	if len(kv) != 3 {
		t.Errorf("len = %d", len(kv))
	}

	_, err = ReadKeyValue(strings.NewReader("good=1\nbad line\n"))
	if err == nil {
		t.Error("строка без '=' без ошибки")
	}
	if err != nil && !strings.Contains(err.Error(), `invalid line: "bad line"`) {
		t.Errorf("текст ошибки = %q", err.Error())
	}

	empty, err := ReadKeyValue(strings.NewReader(""))
	if err != nil || len(empty) != 0 {
		t.Errorf("ReadKeyValue(пустой) = %v, %v", empty, err)
	}
}

func TestFilterStream(t *testing.T) {
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	if got := FilterStream(strings.NewReader("a1b2c3"), isDigit); got != "123" {
		t.Errorf("FilterStream = %q", got)
	}
	if got := FilterStream(strings.NewReader(""), isDigit); got != "" {
		t.Errorf("FilterStream(пустой) = %q", got)
	}
	if got := FilterStream(strings.NewReader("abc"), isDigit); got != "" {
		t.Errorf("FilterStream(нет совпадений) = %q", got)
	}
}
