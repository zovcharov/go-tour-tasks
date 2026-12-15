package task5

import (
	"io"
	"strings"
	"testing"
)

func TestReadExactly(t *testing.T) {
	got, err := ReadExactly(strings.NewReader("hello, world"), 5)
	if err != nil || string(got) != "hello" {
		t.Errorf("ReadExactly = (%q, %v)", got, err)
	}
	got, err = ReadExactly(strings.NewReader("abc"), 3)
	if err != nil || string(got) != "abc" {
		t.Errorf("ReadExactly(точно) = (%q, %v)", got, err)
	}
	_, err = ReadExactly(strings.NewReader("ab"), 5)
	if err == nil {
		t.Error("ReadExactly(мало данных) без ошибки")
	}
	if err != nil && err.Error() != "expected 5 bytes, got 2" {
		t.Errorf("текст ошибки = %q", err.Error())
	}
	got, err = ReadExactly(strings.NewReader("x"), 0)
	if err != nil || len(got) != 0 {
		t.Errorf("ReadExactly(0) = (%v, %v)", got, err)
	}
}

func TestDrainAndCount(t *testing.T) {
	n, err := DrainAndCount(strings.NewReader("hello"))
	if err != nil || n != 5 {
		t.Errorf("DrainAndCount = (%d, %v)", n, err)
	}
	n, err = DrainAndCount(strings.NewReader(""))
	if err != nil || n != 0 {
		t.Errorf("DrainAndCount(пустой) = (%d, %v)", n, err)
	}
}

func TestFirstLineBytes(t *testing.T) {
	got, err := FirstLineBytes(strings.NewReader("first\nsecond"))
	if err != nil || string(got) != "first" {
		t.Errorf("FirstLineBytes = (%q, %v)", got, err)
	}
	got, err = FirstLineBytes(strings.NewReader("no newline"))
	if err != nil || string(got) != "no newline" {
		t.Errorf("без \\n = (%q, %v)", got, err)
	}
	got, err = FirstLineBytes(strings.NewReader("\nrest"))
	if err != nil || len(got) != 0 {
		t.Errorf("пустая первая строка = (%q, %v)", got, err)
	}
	_, err = FirstLineBytes(strings.NewReader(""))
	if err != io.EOF {
		t.Errorf("пустой поток = %v, want EOF", err)
	}
}
