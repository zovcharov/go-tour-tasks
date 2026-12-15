package task4

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteString(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteString(&buf, "hello"); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "hello" {
		t.Errorf("buf = %q", buf.String())
	}
}

func TestWriteLines(t *testing.T) {
	var buf bytes.Buffer
	err := WriteLines(&buf, []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "a\nb\nc\n" {
		t.Errorf("buf = %q", buf.String())
	}
	var empty bytes.Buffer
	if err := WriteLines(&empty, nil); err != nil || empty.Len() != 0 {
		t.Errorf("WriteLines(nil) = %v, %q", err, empty.String())
	}
}

func TestCopyUpper(t *testing.T) {
	var buf bytes.Buffer
	err := CopyUpper(&buf, strings.NewReader("hello world"))
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "HELLO WORLD" {
		t.Errorf("buf = %q", buf.String())
	}
	var empty bytes.Buffer
	if err := CopyUpper(&empty, strings.NewReader("")); err != nil || empty.Len() != 0 {
		t.Errorf("CopyUpper(пустой) = %v, %q", err, empty.String())
	}
}

func TestRepeat(t *testing.T) {
	var buf bytes.Buffer
	if err := Repeat(&buf, "ab", 3); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "ababab" {
		t.Errorf("buf = %q", buf.String())
	}
	var zero bytes.Buffer
	if err := Repeat(&zero, "x", 0); err != nil || zero.Len() != 0 {
		t.Errorf("Repeat(0) = %v, %q", err, zero.String())
	}
	var neg bytes.Buffer
	if err := Repeat(&neg, "x", -1); err != nil || neg.Len() != 0 {
		t.Errorf("Repeat(-1) = %v, %q", err, neg.String())
	}
}
