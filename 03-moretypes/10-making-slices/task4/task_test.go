package task4

import (
	"reflect"
	"testing"
)

func TestRepeat(t *testing.T) {
	cases := []struct {
		s    string
		n    int
		want []string
	}{
		{"ab", 3, []string{"ab", "ab", "ab"}},
		{"x", 1, []string{"x"}},
		{"x", 0, []string{}},
		{"x", -2, []string{}},
		{"", 2, []string{"", ""}},
	}
	for _, c := range cases {
		if got := Repeat(c.s, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Repeat(%q, %d) = %v, want %v", c.s, c.n, got, c.want)
		}
	}
}

func TestChars(t *testing.T) {
	cases := []struct {
		s    string
		want []string
	}{
		{"abc", []string{"a", "b", "c"}},
		{"", []string{}},
		{"a", []string{"a"}},
	}
	for _, c := range cases {
		if got := Chars(c.s); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Chars(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestRepeatString(t *testing.T) {
	cases := []struct {
		s    string
		n    int
		want string
	}{
		{"ab", 3, "ababab"},
		{"x", 1, "x"},
		{"x", 0, ""},
		{"x", -1, ""},
		{"", 5, ""},
	}
	for _, c := range cases {
		if got := RepeatString(c.s, c.n); got != c.want {
			t.Errorf("RepeatString(%q, %d) = %q, want %q", c.s, c.n, got, c.want)
		}
	}
}
