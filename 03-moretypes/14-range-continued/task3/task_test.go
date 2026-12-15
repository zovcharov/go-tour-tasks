package task3

import (
	"reflect"
	"testing"
)

func TestCopy(t *testing.T) {
	src := []int{1, 2, 3}
	got := Copy(src)
	if !reflect.DeepEqual(got, src) {
		t.Errorf("Copy = %v", got)
	}
	got[0] = 99
	if src[0] != 1 {
		t.Error("копия разделяет память")
	}
	if got := Copy(nil); len(got) != 0 {
		t.Errorf("Copy(nil) = %v", got)
	}
}

func TestDoubled(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 3}, []int{2, 4, 6}},
		{[]int{-1, 0}, []int{-2, 0}},
		{nil, []int{}},
	}
	for _, c := range cases {
		if got := Doubled(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Doubled(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestStrings(t *testing.T) {
	cases := []struct {
		in   []int
		want []string
	}{
		{[]int{1, 2, 3}, []string{"1", "2", "3"}},
		{[]int{-5, 0, 100}, []string{"-5", "0", "100"}},
		{nil, []string{}},
	}
	for _, c := range cases {
		if got := Strings(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Strings(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
