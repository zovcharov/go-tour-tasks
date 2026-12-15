package task4

import (
	"reflect"
	"testing"
)

func TestBuildIndex(t *testing.T) {
	docs := map[string]string{
		"a.txt": "go is great",
		"b.txt": "go is fun",
		"c.txt": "great fun great",
	}
	idx := BuildIndex(docs)

	cases := []struct {
		word string
		want []string
	}{
		{"go", []string{"a.txt", "b.txt"}},
		{"is", []string{"a.txt", "b.txt"}},
		{"great", []string{"a.txt", "c.txt"}},
		{"fun", []string{"b.txt", "c.txt"}},
		{"missing", nil},
	}
	for _, c := range cases {
		if got := idx[c.word]; !reflect.DeepEqual(got, c.want) {
			t.Errorf("idx[%q] = %v, want %v", c.word, got, c.want)
		}
	}
}

func TestBuildIndexNoDuplicates(t *testing.T) {
	docs := map[string]string{"a.txt": "go go go"}
	idx := BuildIndex(docs)
	if got := idx["go"]; !reflect.DeepEqual(got, []string{"a.txt"}) {
		t.Errorf("idx[go] = %v, want [a.txt]", got)
	}
}

func TestBuildIndexEmpty(t *testing.T) {
	idx := BuildIndex(nil)
	if idx == nil || len(idx) != 0 {
		t.Errorf("BuildIndex(nil) = %v", idx)
	}
	idx = BuildIndex(map[string]string{"empty.txt": ""})
	if len(idx) != 0 {
		t.Errorf("пустой документ дал слова: %v", idx)
	}
}
