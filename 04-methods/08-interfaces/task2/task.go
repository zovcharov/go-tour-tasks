package task2

// Speaker — говорящий.
type Speaker interface {
	Speak() string
}

// Dog — собака.
type Dog struct {
	Name string
}

// Speak возвращает "Woof!".
func (d Dog) Speak() string {
	// TODO
	return ""
}

// Cat — кошка.
type Cat struct {
	Name string
}

// Speak возвращает "Meow!".
func (c Cat) Speak() string {
	// TODO
	return ""
}

// Robot — робот.
type Robot struct {
	Model string
}

// Speak возвращает "Beep boop.".
func (r Robot) Speak() string {
	// TODO
	return ""
}

// Chorus возвращает реплики всех говорящих.
func Chorus(speakers []Speaker) []string {
	// TODO
	return nil
}

// SpeakAll возвращает реплики через ", ".
func SpeakAll(speakers []Speaker) string {
	// TODO
	return ""
}
