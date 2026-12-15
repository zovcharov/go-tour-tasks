package task4

// Thermostat — термостат с диапазоном 10-30 °C.
type Thermostat struct {
	temp float64
}

const (
	MinTemp = 10.0
	MaxTemp = 30.0
)

// NewThermostat создаёт термостат (initial зажимается в диапазон).
func NewThermostat(initial float64) *Thermostat {
	return &Thermostat{} // TODO
}

// Set устанавливает температуру, если она в диапазоне.
func (t *Thermostat) Set(temp float64) bool {
	// TODO
	return false
}

// Raise повышает температуру на delta (не выше MaxTemp).
func (t *Thermostat) Raise(delta float64) {
	// TODO
}

// Lower понижает температуру на delta (не ниже MinTemp).
func (t *Thermostat) Lower(delta float64) {
	// TODO
}

// Temp возвращает текущую температуру.
func (t Thermostat) Temp() float64 {
	// TODO
	return -1
}
