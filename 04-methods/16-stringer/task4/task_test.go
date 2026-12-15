package task4

import "testing"

func TestIntListString(t *testing.T) {
	cases := []struct {
		l    IntList
		want string
	}{
		{IntList{1, 2, 3}, "[1, 2, 3]"},
		{IntList{}, "[]"},
		{nil, "[]"},
		{IntList{5}, "[5]"},
		{IntList{-1, 0}, "[-1, 0]"},
	}
	for _, c := range cases {
		if got := c.l.String(); got != c.want {
			t.Errorf("IntList.String = %q, want %q", got, c.want)
		}
	}
}

func TestStringSetString(t *testing.T) {
	s := StringSet{"b": true, "a": true, "c": true}
	if got := s.String(); got != "{a, b, c}" {
		t.Errorf("StringSet.String = %q", got)
	}
	if got := (StringSet{}).String(); got != "{}" {
		t.Errorf("пустое множество = %q", got)
	}
}

func TestPairString(t *testing.T) {
	if got := (Pair{"age", 30}).String(); got != "age=30" {
		t.Errorf("Pair.String = %q", got)
	}
	if got := (Pair{"x", -5}).String(); got != "x=-5" {
		t.Errorf("Pair.String = %q", got)
	}
}

func TestPairsString(t *testing.T) {
	ps := Pairs{{"a", 1}, {"b", 2}}
	if got := ps.String(); got != "a=1, b=2" {
		t.Errorf("Pairs.String = %q", got)
	}
	if got := (Pairs{}).String(); got != "" {
		t.Errorf("пустой Pairs = %q", got)
	}
}
