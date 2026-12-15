package task2

import (
	"reflect"
	"testing"
)

func TestIndices(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{10, 20, 30}, []int{0, 1, 2}},
		{nil, []int{}},
		{[]int{5}, []int{0}},
	}
	for _, c := range cases {
		if got := Indices(c.nums); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Indices = %v, want %v", got, c.want)
		}
	}
}

func TestIndicesWhere(t *testing.T) {
	nums := []int{5, 3, 5, 1, 5}
	cases := []struct {
		x    int
		want []int
	}{
		{5, []int{0, 2, 4}},
		{3, []int{1}},
		{7, []int{}},
	}
	for _, c := range cases {
		if got := IndicesWhere(nums, c.x); !reflect.DeepEqual(got, c.want) {
			t.Errorf("IndicesWhere(%d) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestByteIndices(t *testing.T) {
	cases := []struct {
		s    string
		want []int
	}{
		{"abc", []int{0, 1, 2}},
		{"аб", []int{0, 2}},       // каждая кириллическая буква — 2 байта
		{"aбв", []int{0, 1, 3}},   // a — 1 байт, б/в — по 2
		{"", []int{}},
		{"日", []int{0}},          // одна руна из 3 байт
	}
	for _, c := range cases {
		if got := ByteIndices(c.s); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ByteIndices(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}
