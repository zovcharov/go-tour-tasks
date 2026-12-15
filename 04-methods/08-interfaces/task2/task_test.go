package task2

import (
	"reflect"
	"testing"
)

func TestSpeak(t *testing.T) {
	if got := (Dog{Name: "Рекс"}).Speak(); got != "Woof!" {
		t.Errorf("Dog.Speak = %q", got)
	}
	if got := (Cat{Name: "Мурка"}).Speak(); got != "Meow!" {
		t.Errorf("Cat.Speak = %q", got)
	}
	if got := (Robot{Model: "R2D2"}).Speak(); got != "Beep boop." {
		t.Errorf("Robot.Speak = %q", got)
	}
}

func TestChorus(t *testing.T) {
	speakers := []Speaker{Dog{"a"}, Cat{"b"}, Dog{"c"}}
	got := Chorus(speakers)
	want := []string{"Woof!", "Meow!", "Woof!"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Chorus = %v, want %v", got, want)
	}
	if got := Chorus(nil); len(got) != 0 {
		t.Errorf("Chorus(nil) = %v", got)
	}
}

func TestSpeakAll(t *testing.T) {
	speakers := []Speaker{Dog{"a"}, Cat{"b"}}
	if got := SpeakAll(speakers); got != "Woof!, Meow!" {
		t.Errorf("SpeakAll = %q", got)
	}
	if got := SpeakAll(nil); got != "" {
		t.Errorf("SpeakAll(nil) = %q", got)
	}
	if got := SpeakAll([]Speaker{Robot{"x"}}); got != "Beep boop." {
		t.Errorf("SpeakAll один = %q", got)
	}
}
