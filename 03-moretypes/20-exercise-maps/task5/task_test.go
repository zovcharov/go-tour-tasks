package task5

import "testing"

var orders = []Order{
	{"ann", 100},
	{"bob", 50},
	{"ann", 200},
	{"cat", 500},
	{"bob", 150},
}

func TestTotalByUser(t *testing.T) {
	got := TotalByUser(orders)
	want := map[string]int{"ann": 300, "bob": 200, "cat": 500}
	if len(got) != len(want) {
		t.Fatalf("TotalByUser = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("TotalByUser[%q] = %d, want %d", k, got[k], v)
		}
	}
	if got := TotalByUser(nil); len(got) != 0 {
		t.Errorf("TotalByUser(nil) = %v", got)
	}
}

func TestCountByUser(t *testing.T) {
	got := CountByUser(orders)
	want := map[string]int{"ann": 2, "bob": 2, "cat": 1}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("CountByUser[%q] = %d, want %d", k, got[k], v)
		}
	}
}

func TestTopUser(t *testing.T) {
	name, total := TopUser(orders)
	if name != "cat" || total != 500 {
		t.Errorf("TopUser = (%q, %d), want (cat, 500)", name, total)
	}
	name, total = TopUser(nil)
	if name != "" || total != 0 {
		t.Errorf("TopUser(nil) = (%q, %d)", name, total)
	}
	one := []Order{{"solo", 42}}
	name, total = TopUser(one)
	if name != "solo" || total != 42 {
		t.Errorf("TopUser(один) = (%q, %d)", name, total)
	}
}
