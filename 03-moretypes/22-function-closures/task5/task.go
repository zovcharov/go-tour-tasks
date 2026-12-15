package task5

// TrafficLight возвращает функцию, циклически переключающую цвет.
func TrafficLight() func() string {
	return func() string { return "" } // TODO
}

// StepCounter возвращает функцию, идущую от start с шагом step.
func StepCounter(start, step int) func() int {
	return func() int { return -1 } // TODO
}
