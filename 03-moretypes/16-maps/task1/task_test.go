package task1

import "testing"

var scores = map[string]int{"ann": 10, "bob": 0, "cat": 5}

func TestGet(t *testing.T) {
	cases := []struct {
		key  string
		want int
		ok   bool
	}{
		{"ann", 10, true},
		{"bob", 0, true}, // значение 0, но ключ есть!
		{"nobody", 0, false},
	}
	for _, c := range cases {
		got, ok := Get(scores, c.key)
		if got != c.want || ok != c.ok {
			t.Errorf("Get(%q) = (%d, %v), want (%d, %v)", c.key, got, ok, c.want, c.ok)
		}
	}
	if _, ok := Get(nil, "x"); ok {
		t.Error("Get(nil) ok = true")
	}
}

func TestGetOrDefault(t *testing.T) {
	cases := []struct {
		key  string
		def  int
		want int
	}{
		{"ann", 99, 10},
		{"bob", 99, 0},
		{"nobody", 99, 99},
		{"nobody", -1, -1},
	}
	for _, c := range cases {
		if got := GetOrDefault(scores, c.key, c.def); got != c.want {
			t.Errorf("GetOrDefault(%q, %d) = %d, want %d", c.key, c.def, got, c.want)
		}
	}
}

func TestHas(t *testing.T) {
	if !Has(scores, "ann") {
		t.Error("Has(ann) = false")
	}
	if !Has(scores, "bob") {
		t.Error("Has(bob) = false — ключ с нулевым значением всё равно есть")
	}
	if Has(scores, "nobody") {
		t.Error("Has(nobody) = true")
	}
	if Has(nil, "x") {
		t.Error("Has(nil) = true")
	}
}
