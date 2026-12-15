package task5

// State — состояние автомата.
type State interface {
	Next() State
	Name() string
}

// Running — работающее состояние.
type Running struct {
	Step int
}

// Next возвращает следующее состояние (nil после 3 шагов).
func (r Running) Next() State {
	// TODO
	return nil
}

// Name возвращает имя состояния.
func (r Running) Name() string {
	// TODO
	return ""
}

// Idle — состояние ожидания.
type Idle struct{}

// Next запускает автомат.
func (Idle) Next() State {
	// TODO
	return nil
}

// Name возвращает имя состояния.
func (Idle) Name() string {
	// TODO
	return ""
}

// Simulate возвращает имена состояний от start до остановки.
func Simulate(start State, maxSteps int) []string {
	// TODO
	return nil
}

// IsStopped возвращает true для nil-состояния.
func IsStopped(s State) bool {
	// TODO
	return false
}
