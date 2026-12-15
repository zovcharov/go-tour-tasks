package task3

import (
	"reflect"
	"testing"
)

var mixed = []any{1, "a", 2, "b", 3.5, true, "c"}

func TestCountByType(t *testing.T) {
	got := CountByType(mixed)
	want := map[string]int{"int": 2, "string": 3, "float64": 1, "bool": 1}
	if len(got) != len(want) {
		t.Fatalf("CountByType = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("CountByType[%q] = %d, want %d", k, got[k], v)
		}
	}
	if got := CountByType(nil); len(got) != 0 {
		t.Errorf("CountByType(nil) = %v", got)
	}
}

func TestSumInts(t *testing.T) {
	if got := SumInts(mixed); got != 3 {
		t.Errorf("SumInts = %d, want 3", got)
	}
	if got := SumInts(nil); got != 0 {
		t.Errorf("SumInts(nil) = %d", got)
	}
	if got := SumInts([]any{"a", 1.5, true}); got != 0 {
		t.Errorf("SumInts(без int) = %d", got)
	}
}

func TestJoinStrings(t *testing.T) {
	if got := JoinStrings(mixed, "-"); got != "a-b-c" {
		t.Errorf("JoinStrings = %q", got)
	}
	if got := JoinStrings(nil, "-"); got != "" {
		t.Errorf("JoinStrings(nil) = %q", got)
	}
}

func TestFilterType(t *testing.T) {
	got := FilterType(mixed, "string")
	if !reflect.DeepEqual(got, []any{"a", "b", "c"}) {
		t.Errorf("FilterType(string) = %v", got)
	}
	if got := FilterType(mixed, "int"); !reflect.DeepEqual(got, []any{1, 2}) {
		t.Errorf("FilterType(int) = %v", got)
	}
	if got := FilterType(mixed, "map"); len(got) != 0 {
		t.Errorf("FilterType(map) = %v", got)
	}
}
