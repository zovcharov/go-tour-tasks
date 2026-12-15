package task4

// Cmd — команда.
type Cmd interface {
	isCmd()
}

// PrintCmd — печать текста.
type PrintCmd struct {
	Text string
}

// isCmd помечает тип как команду.
func (PrintCmd) isCmd() {}

// AddCmd — сложение чисел.
type AddCmd struct {
	A, B int
}

// isCmd помечает тип как команду.
func (AddCmd) isCmd() {}

// SleepCmd — пауза.
type SleepCmd struct {
	Ms int
}

// isCmd помечает тип как команду.
func (SleepCmd) isCmd() {}

// UnknownCmd — неизвестная команда.
type UnknownCmd struct{}

// isCmd помечает тип как команду.
func (UnknownCmd) isCmd() {}

// Execute выполняет команду.
func Execute(cmd Cmd) string {
	// TODO: switch cmd := cmd.(type)
	return ""
}
