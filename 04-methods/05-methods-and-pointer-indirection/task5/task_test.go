package task5

import "testing"

func TestUpper(t *testing.T) {
	txt := Text{"golang"}
	if got := txt.Upper(); got != "GOLANG" {
		t.Errorf("Upper = %q", got)
	}
	if txt.S != "golang" {
		t.Error("Upper изменил объект")
	}
}

func TestSet(t *testing.T) {
	txt := Text{"old"}
	txt.Set("new")
	if txt.S != "new" {
		t.Errorf("после Set: %q", txt.S)
	}
}

func TestEmpty(t *testing.T) {
	if !(Text{""}).Empty() {
		t.Error("Empty(\"\") = false")
	}
	if (Text{"x"}).Empty() {
		t.Error("Empty(\"x\") = true")
	}
}

func TestChainDemo(t *testing.T) {
	if got := ChainDemo(); got != "GOLANG" {
		t.Errorf("ChainDemo = %q", got)
	}
}

func TestArrayElement(t *testing.T) {
	if got := ArrayElement(); got != "GO2" {
		t.Errorf("ArrayElement = %q", got)
	}
}
