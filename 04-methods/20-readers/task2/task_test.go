package task2

import (
	"reflect"
	"strings"
	"testing"
)

const sample = "first line\nsecond\nthird line here\nfourth"

func TestCountLines(t *testing.T) {
	if got := CountLines(strings.NewReader(sample)); got != 4 {
		t.Errorf("CountLines = %d", got)
	}
	if got := CountLines(strings.NewReader("")); got != 0 {
		t.Errorf("CountLines(пустой) = %d", got)
	}
	if got := CountLines(strings.NewReader("one")); got != 1 {
		t.Errorf("CountLines(одна) = %d", got)
	}
}

func TestLines(t *testing.T) {
	got := Lines(strings.NewReader(sample))
	want := []string{"first line", "second", "third line here", "fourth"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Lines = %v", got)
	}
	if got := Lines(strings.NewReader("")); len(got) != 0 {
		t.Errorf("Lines(пустой) = %v", got)
	}
}

func TestLongestLine(t *testing.T) {
	if got := LongestLine(strings.NewReader(sample)); got != "third line here" {
		t.Errorf("LongestLine = %q", got)
	}
	if got := LongestLine(strings.NewReader("")); got != "" {
		t.Errorf("LongestLine(пустой) = %q", got)
	}
}

func TestFirstLine(t *testing.T) {
	if got := FirstLine(strings.NewReader(sample)); got != "first line" {
		t.Errorf("FirstLine = %q", got)
	}
	if got := FirstLine(strings.NewReader("")); got != "" {
		t.Errorf("FirstLine(пустой) = %q", got)
	}
}

func TestGrepLines(t *testing.T) {
	got := GrepLines(strings.NewReader(sample), "line")
	want := []string{"first line", "third line here"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GrepLines = %v", got)
	}
	if got := GrepLines(strings.NewReader(sample), "zzz"); len(got) != 0 {
		t.Errorf("GrepLines(zzz) = %v", got)
	}
}
