package task5

import (
	"reflect"
	"testing"
)

func TestCategoryTree(t *testing.T) {
	tree := CategoryTree()
	if len(tree) != 6 {
		t.Fatalf("len = %d, want 6", len(tree))
	}
	if tree["root"].Parent != "" {
		t.Errorf("root.Parent = %q", tree["root"].Parent)
	}
	if tree["phones"].Parent != "electronics" {
		t.Errorf("phones.Parent = %q", tree["phones"].Parent)
	}
}

func TestParentOf(t *testing.T) {
	tree := CategoryTree()
	cases := []struct {
		name   string
		parent string
		ok     bool
	}{
		{"phones", "electronics", true},
		{"fiction", "books", true},
		{"electronics", "root", true},
		{"root", "", false}, // у корня родителя нет
		{"unknown", "", false},
	}
	for _, c := range cases {
		parent, ok := ParentOf(tree, c.name)
		if parent != c.parent || ok != c.ok {
			t.Errorf("ParentOf(%q) = (%q, %v), want (%q, %v)",
				c.name, parent, ok, c.parent, c.ok)
		}
	}
}

func TestChildrenOf(t *testing.T) {
	tree := CategoryTree()
	cases := []struct {
		name string
		want []string
	}{
		{"root", []string{"books", "electronics"}},
		{"electronics", []string{"laptops", "phones"}},
		{"books", []string{"fiction"}},
		{"phones", []string{}},
		{"unknown", []string{}},
	}
	for _, c := range cases {
		if got := ChildrenOf(tree, c.name); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ChildrenOf(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}
