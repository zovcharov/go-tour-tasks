package task4

import (
	"reflect"
	"testing"
)

func TestNumbered(t *testing.T) {
	cases := []struct {
		items []string
		want  []string
	}{
		{[]string{"a", "b"}, []string{"0: a", "1: b"}},
		{nil, []string{}},
		{[]string{"x"}, []string{"0: x"}},
	}
	for _, c := range cases {
		if got := Numbered(c.items); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Numbered = %v, want %v", got, c.want)
		}
	}
}

func TestBullet(t *testing.T) {
	cases := []struct {
		items []string
		want  string
	}{
		{[]string{"a", "b"}, "- a\n- b\n"},
		{[]string{"one"}, "- one\n"},
		{nil, ""},
	}
	for _, c := range cases {
		if got := Bullet(c.items); got != c.want {
			t.Errorf("Bullet = %q, want %q", got, c.want)
		}
	}
}

func TestReverse(t *testing.T) {
	cases := []struct {
		items []string
		want  []string
	}{
		{[]string{"a", "b", "c"}, []string{"c", "b", "a"}},
		{[]string{"x"}, []string{"x"}},
		{nil, []string{}},
	}
	for _, c := range cases {
		if got := Reverse(c.items); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Reverse = %v, want %v", got, c.want)
		}
	}
	// вход не мутируется
	in := []string{"a", "b"}
	_ = Reverse(in)
	if !reflect.DeepEqual(in, []string{"a", "b"}) {
		t.Errorf("вход изменился: %v", in)
	}
}
