package task2

import (
	"fmt"
	"testing"
)

func TestString(t *testing.T) {
	if got := (Person{"Alice", 30}).String(); got != "Alice (30)" {
		t.Errorf("Person.String = %q", got)
	}
	if got := (Point{3, 4}).String(); got != "(3, 4)" {
		t.Errorf("Point.String = %q", got)
	}
	if got := (Range{1, 10}).String(); got != "[1..10]" {
		t.Errorf("Range.String = %q", got)
	}
	if got := (Range{5, 5}).String(); got != "[5..5]" {
		t.Errorf("Range.String = %q", got)
	}
	if got := (Range{10, 1}).String(); got != "empty" {
		t.Errorf("Range.String = %q", got)
	}
}

func TestFmtUsesString(t *testing.T) {
	// fmt автоматически вызывает String()
	p := Person{"Bob", 25}
	if got := fmt.Sprintf("%v", p); got != "Bob (25)" {
		t.Errorf("Sprintf(%%v) = %q", got)
	}
	if got := fmt.Sprintf("%s", Point{1, 2}); got != "(1, 2)" {
		t.Errorf("Sprintf(%%s) = %q", got)
	}
}
