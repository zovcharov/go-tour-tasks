package task2

import (
	"reflect"
	"testing"
)

func TestDescribeAll(t *testing.T) {
	items := []Describer{
		Book{Title: "Go", Author: "Donovan"},
		Movie{Title: "Dune", Year: 2021},
	}
	got := DescribeAll(items)
	want := []string{"Go by Donovan", "Dune"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DescribeAll = %v, want %v", got, want)
	}
	if got := DescribeAll(nil); len(got) != 0 {
		t.Errorf("DescribeAll(nil) = %v", got)
	}
}

func TestJoinDescriptions(t *testing.T) {
	items := []Describer{
		Book{Title: "A", Author: "X"},
		Movie{Title: "B", Year: 2000},
	}
	if got := JoinDescriptions(items, "; "); got != "A by X; B" {
		t.Errorf("JoinDescriptions = %q", got)
	}
	if got := JoinDescriptions(nil, ", "); got != "" {
		t.Errorf("JoinDescriptions(nil) = %q", got)
	}
}
