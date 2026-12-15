package task3

import (
	"reflect"
	"testing"
)

func TestToggleAll(t *testing.T) {
	d1 := &SmartDevice{Name: "lamp", State: "off"}
	d2 := &SmartDevice{Name: "tv", State: "on"}
	ToggleAll([]Switchable{d1, d2})
	if d1.State != "on" || d2.State != "off" {
		t.Errorf("после ToggleAll: %s, %s", d1.State, d2.State)
	}
	ToggleAll(nil)
}

func TestReadAll(t *testing.T) {
	d1 := &SmartDevice{Name: "lamp", State: "on"}
	d2 := &SmartDevice{Name: "tv", State: "off"}
	got := ReadAll([]Readable{d1, d2})
	want := []string{"lamp: on", "tv: off"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadAll = %v, want %v", got, want)
	}
	if got := ReadAll(nil); len(got) != 0 {
		t.Errorf("ReadAll(nil) = %v", got)
	}
}

func TestSameTypeBothInterfaces(t *testing.T) {
	// один тип удовлетворяет обоим интерфейсам
	d := &SmartDevice{Name: "x", State: "off"}
	ToggleAll([]Switchable{d})
	if got := ReadAll([]Readable{d}); got[0] != "x: on" {
		t.Errorf("ReadAll после Toggle: %v", got)
	}
}
