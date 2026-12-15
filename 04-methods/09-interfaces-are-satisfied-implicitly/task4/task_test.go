package task4

import "testing"

func TestSpeak(t *testing.T) {
	if got := (Dog{}).Speak(); got != "Woof!" {
		t.Errorf("Dog.Speak = %q", got)
	}
	if got := (Cat{}).Speak(); got != "Meow!" {
		t.Errorf("Cat.Speak = %q", got)
	}
}

func TestMakeNoise(t *testing.T) {
	if got := MakeNoise(Dog{}); got != "Woof!" {
		t.Errorf("MakeNoise(Dog) = %q", got)
	}
	if got := MakeNoise(Cat{}); got != "Meow!" {
		t.Errorf("MakeNoise(Cat) = %q", got)
	}
}
