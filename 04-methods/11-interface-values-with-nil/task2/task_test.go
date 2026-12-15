package task2

import (
	"sort"
	"testing"
)

func TestCache(t *testing.T) {
	c := NewCache()
	c.Put("a", NewProduct("apple"))
	var nilProduct *Product
	c.Put("b", nilProduct) // интерфейс с nil внутри

	if item, ok := c.Get("a"); !ok || item.Name() != "apple" {
		t.Errorf("Get(a) = %v, %v", item, ok)
	}
	if item, ok := c.Get("b"); !ok {
		t.Error("Get(b) = false, хотя nil-указатель был положен")
	} else if item.Name() != "unknown" {
		t.Errorf("Get(b).Name() = %q", item.Name())
	}
	if _, ok := c.Get("zzz"); ok {
		t.Error("Get(zzz) = true")
	}

	names := c.Names()
	sort.Strings(names)
	if len(names) != 2 || names[0] != "apple" || names[1] != "unknown" {
		t.Errorf("Names = %v", names)
	}
}
