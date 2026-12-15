package task5

import (
	"reflect"
	"testing"
)

func TestAsIntSlice(t *testing.T) {
	got, ok := AsIntSlice([]int{1, 2, 3})
	if !ok || !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("AsIntSlice([]int) = %v, %v", got, ok)
	}
	got, ok = AsIntSlice([]any{1, 2, 3})
	if !ok || !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("AsIntSlice([]any) = %v, %v", got, ok)
	}
	if _, ok := AsIntSlice([]any{1, "x"}); ok {
		t.Error("AsIntSlice(со строкой) = true")
	}
	if _, ok := AsIntSlice("nope"); ok {
		t.Error("AsIntSlice(строка) = true")
	}
}

func TestAsFloatSlice(t *testing.T) {
	got, ok := AsFloatSlice([]float64{1.5, 2.5})
	if !ok || !reflect.DeepEqual(got, []float64{1.5, 2.5}) {
		t.Errorf("AsFloatSlice = %v, %v", got, ok)
	}
	got, ok = AsFloatSlice([]any{1, 2.5, 3})
	if !ok || !reflect.DeepEqual(got, []float64{1, 2.5, 3}) {
		t.Errorf("AsFloatSlice(смешанные) = %v, %v", got, ok)
	}
	if _, ok := AsFloatSlice([]any{"x"}); ok {
		t.Error("AsFloatSlice(строка) = true")
	}
}

func TestSumAny(t *testing.T) {
	cases := []struct {
		v    any
		want float64
		ok   bool
	}{
		{[]int{1, 2, 3}, 6, true},
		{[]float64{1.5, 2.5}, 4, true},
		{[]any{1, 2.5, 3}, 6.5, true},
		{[]any{1, "x"}, 0, false},
		{"nope", 0, false},
		{[]int{}, 0, true},
	}
	for _, c := range cases {
		got, ok := SumAny(c.v)
		if got != c.want || ok != c.ok {
			t.Errorf("SumAny(%v) = (%v, %v), want (%v, %v)", c.v, got, ok, c.want, c.ok)
		}
	}
}

func TestMapValues(t *testing.T) {
	m := map[string]any{"a": 1, "b": "x"}
	got := MapValues(m)
	if len(got) != 2 {
		t.Fatalf("MapValues = %v", got)
	}
	seen := map[any]bool{}
	for _, v := range got {
		seen[v] = true
	}
	if !seen[1] || !seen["x"] {
		t.Errorf("MapValues = %v, want значения 1 и x", got)
	}
	if got := MapValues(nil); len(got) != 0 {
		t.Errorf("MapValues(nil) = %v", got)
	}
}
