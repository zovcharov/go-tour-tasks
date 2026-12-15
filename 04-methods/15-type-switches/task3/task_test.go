package task3

import (
	"reflect"
	"sort"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{nil, "empty"},
		{42, "number"},
		{int64(5), "number"},
		{3.14, "number"},
		{"hello", "text"},
		{"", "empty text"},
		{true, "flag"},
		{false, "flag"},
		{[]int{1}, "list"},
		{[]string{"a"}, "list"},
		{[]any{1}, "list"},
		{map[string]any{}, "object"},
		{struct{}{}, "unknown"},
	}
	for _, c := range cases {
		if got := Classify(c.v); got != c.want {
			t.Errorf("Classify(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestGroupByKind(t *testing.T) {
	values := []any{1, "a", 2.5, true, "", nil, []int{1}}
	got := GroupByKind(values)

	if len(got["number"]) != 2 {
		t.Errorf("number: %v", got["number"])
	}
	if len(got["text"]) != 1 || got["text"][0] != "a" {
		t.Errorf("text: %v", got["text"])
	}
	if len(got["flag"]) != 1 {
		t.Errorf("flag: %v", got["flag"])
	}
	if len(got["empty text"]) != 1 {
		t.Errorf("empty text: %v", got["empty text"])
	}
	if len(got["empty"]) != 1 {
		t.Errorf("empty: %v", got["empty"])
	}
	if len(got["list"]) != 1 {
		t.Errorf("list: %v", got["list"])
	}
	// порядок внутри группы — как во входе
	nums := got["number"]
	sort.Slice(nums, func(i, j int) bool { return nums[i].(int) < nums[j].(int) })
	if !reflect.DeepEqual(nums, []any{1, 2.5}) {
		t.Errorf("number group = %v", nums)
	}
}
