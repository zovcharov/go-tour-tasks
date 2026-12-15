package task4

// Speaker — говорящий.
type Speaker interface {
	Speak() string
}

// Dog — собака.
type Dog struct{}

// Speak возвращает "Woof!".
func (d Dog) Speak() string {
	// TODO
	return ""
}

// Cat — кошка.
type Cat struct{}

// Speak возвращает "Meow!".
func (c Cat) Speak() string {
	// TODO
	return ""
}

// Проверки на этапе компиляции: оба типа реализуют Speaker.
var _ Speaker = Dog{}
// TODO: добавьте такую же проверку для Cat

// MakeNoise возвращает звук говорящего.
func MakeNoise(s Speaker) string {
	// TODO
	return ""
}
