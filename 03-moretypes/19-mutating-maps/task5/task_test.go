package task5

import (
	"reflect"
	"testing"
)

func TestGroupByFirstLetter(t *testing.T) {
	words := []string{"apple", "avocado", "banana", "blueberry", "cherry"}
	got := GroupByFirstLetter(words)
	if !reflect.DeepEqual(got["a"], []string{"apple", "avocado"}) {
		t.Errorf("a = %v", got["a"])
	}
	if !reflect.DeepEqual(got["b"], []string{"banana", "blueberry"}) {
		t.Errorf("b = %v", got["b"])
	}
	if !reflect.DeepEqual(got["c"], []string{"cherry"}) {
		t.Errorf("c = %v", got["c"])
	}
	if len(got) != 3 {
		t.Errorf("групп: %d, want 3", len(got))
	}
	if got2 := GroupByFirstLetter(nil); len(got2) != 0 {
		t.Errorf("GroupByFirstLetter(nil) = %v", got2)
	}
}

func TestGroupByLength(t *testing.T) {
	words := []string{"a", "bb", "cc", "ddd"}
	got := GroupByLength(words)
	if !reflect.DeepEqual(got[1], []string{"a"}) {
		t.Errorf("len 1 = %v", got[1])
	}
	if !reflect.DeepEqual(got[2], []string{"bb", "cc"}) {
		t.Errorf("len 2 = %v", got[2])
	}
	if !reflect.DeepEqual(got[3], []string{"ddd"}) {
		t.Errorf("len 3 = %v", got[3])
	}
}

func TestBucketize(t *testing.T) {
	nums := []int{0, 1, 2, 5, 9, 10, 14}
	got := Bucketize(nums, 5)
	if !reflect.DeepEqual(got[0], []int{0, 1, 2}) {
		t.Errorf("bucket 0 = %v", got[0])
	}
	if !reflect.DeepEqual(got[1], []int{5, 9}) {
		t.Errorf("bucket 1 = %v", got[1])
	}
	if !reflect.DeepEqual(got[2], []int{10, 14}) {
		t.Errorf("bucket 2 = %v", got[2])
	}
	if got2 := Bucketize(nums, 0); len(got2) != 0 {
		t.Errorf("Bucketize(size=0) = %v", got2)
	}
	if got2 := Bucketize(nums, -3); len(got2) != 0 {
		t.Errorf("Bucketize(size<0) = %v", got2)
	}
}
