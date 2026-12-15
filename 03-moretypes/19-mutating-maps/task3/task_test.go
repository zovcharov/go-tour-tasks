package task3

import "testing"

func TestMerge(t *testing.T) {
	dst := map[string]int{"a": 1, "b": 2}
	src := map[string]int{"b": 20, "c": 30}
	Merge(dst, src)
	if dst["a"] != 1 || dst["b"] != 20 || dst["c"] != 30 {
		t.Errorf("dst = %v", dst)
	}
	if len(dst) != 3 {
		t.Errorf("len = %d", len(dst))
	}
	// src не изменился
	if src["b"] != 20 || len(src) != 2 {
		t.Errorf("src изменился: %v", src)
	}
}

func TestMergeSum(t *testing.T) {
	dst := map[string]int{"a": 1, "b": 2}
	src := map[string]int{"b": 20, "c": 30}
	MergeSum(dst, src)
	if dst["b"] != 22 {
		t.Errorf("b = %d, want 22 (2+20)", dst["b"])
	}
	if dst["a"] != 1 || dst["c"] != 30 {
		t.Errorf("dst = %v", dst)
	}
}

func TestMergeNew(t *testing.T) {
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"y": 20, "z": 30}
	got := MergeNew(a, b)
	want := map[string]int{"x": 1, "y": 20, "z": 30}
	if len(got) != len(want) {
		t.Fatalf("MergeNew = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("got[%q] = %d, want %d", k, got[k], v)
		}
	}
	// входы не изменились
	if a["y"] != 2 || b["y"] != 20 {
		t.Error("входные map изменились")
	}
	// nil-входы
	empty := MergeNew(nil, nil)
	if empty == nil || len(empty) != 0 {
		t.Errorf("MergeNew(nil, nil) = %v", empty)
	}
}

func TestMergeNilSafety(t *testing.T) {
	m := map[string]int{"a": 1}
	Merge(m, nil)
	MergeSum(m, nil)
	Merge(nil, m)
	MergeSum(nil, m)
	if m["a"] != 1 || len(m) != 1 {
		t.Errorf("m = %v", m)
	}
}
