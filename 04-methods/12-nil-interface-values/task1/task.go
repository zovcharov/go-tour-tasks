package task1

// Speaker — говорящий.
type Speaker interface {
	Speak() string
}

// Dog — собака.
type Dog struct{}

// Speak возвращает "Woof!".
func (d Dog) Speak() string {
	return "Woof!"
}

// SafeSpeak безопасно вызывает Speak.
func SafeSpeak(s Speaker) (string, bool) {
	// TODO
	return "", false
}

// SpeakOr вызывает Speak или возвращает def для nil.
func SpeakOr(s Speaker, def string) string {
	// TODO
	return ""
}

// IsNil возвращает true для nil-интерфейса.
func IsNil(s Speaker) bool {
	// TODO
	return false
}
