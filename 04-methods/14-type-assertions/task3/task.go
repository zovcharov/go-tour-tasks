package task3

// Speaker — говорящий.
type Speaker interface {
	Speak() string
}

// Mover — движущийся.
type Mover interface {
	Move()
}

// Robot — робот (и говорит, и двигается).
type Robot struct{}

// Speak возвращает "beep".
func (Robot) Speak() string {
	// TODO
	return ""
}

// Move — робот двигается.
func (Robot) Move() {}

// Statue — статуя (только «говорит»).
type Statue struct{}

// Speak возвращает "...".
func (Statue) Speak() string {
	// TODO
	return ""
}

// AsMover проверяет, реализует ли v интерфейс Mover.
func AsMover(v any) (Mover, bool) {
	// TODO
	return nil, false
}

// SpeakIfPossible вызывает Speak, если v — Speaker.
func SpeakIfPossible(v any) string {
	// TODO
	return ""
}

// Both проверяет оба интерфейса.
func Both(v any) bool {
	// TODO
	return false
}
