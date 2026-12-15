package task5

import "testing"

var tree = map[string]any{
	"a": 1,
	"b": []any{"x", 2, []any{"y", 3.5}},
	"c": map[string]any{"d": "z"},
	"e": true, // игнорируется
}

func TestCountLeaves(t *testing.T) {
	numbers, strings := CountLeaves(tree)
	if numbers != 3 || strings != 3 {
		t.Errorf("CountLeaves = (%d, %d), want (3, 3)", numbers, strings)
	}
}

func TestSumNumbers(t *testing.T) {
	if got := SumNumbers(tree); got != 6.5 {
		t.Errorf("SumNumbers = %v, want 6.5", got)
	}
}

func TestSimpleValues(t *testing.T) {
	if n, s := CountLeaves(42); n != 1 || s != 0 {
		t.Errorf("CountLeaves(42) = (%d, %d)", n, s)
	}
	if n, s := CountLeaves("hi"); n != 0 || s != 1 {
		t.Errorf("CountLeaves(hi) = (%d, %d)", n, s)
	}
	if n, s := CountLeaves(nil); n != 0 || s != 0 {
		t.Errorf("CountLeaves(nil) = (%d, %d)", n, s)
	}
	if n, s := CountLeaves(true); n != 0 || s != 0 {
		t.Errorf("CountLeaves(true) = (%d, %d)", n, s)
	}
	if got := SumNumbers(nil); got != 0 {
		t.Errorf("SumNumbers(nil) = %v", got)
	}
	if got := SumNumbers([]any{1, "x", []any{2.5}}); got != 3.5 {
		t.Errorf("SumNumbers(slice) = %v", got)
	}
}
