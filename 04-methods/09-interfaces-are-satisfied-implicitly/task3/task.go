package task3

import "fmt"

// SmartDevice — умное устройство.
type SmartDevice struct {
	Name  string
	State string
}

// Toggle переключает состояние.
func (d *SmartDevice) Toggle() {
	if d.State == "on" {
		d.State = "off"
	} else {
		d.State = "on"
	}
}

// Read возвращает состояние устройства.
func (d SmartDevice) Read() string {
	return fmt.Sprintf("%s: %s", d.Name, d.State)
}

// Charge заряжает устройство (лишний метод — не входит в интерфейсы).
func (d *SmartDevice) Charge() {}

// Switchable — переключаемое устройство.
type Switchable interface {
	Toggle()
}

// Readable — читаемое устройство.
type Readable interface {
	Read() string
}

// ToggleAll переключает все устройства.
func ToggleAll(devices []Switchable) {
	// TODO
}

// ReadAll возвращает показания всех устройств.
func ReadAll(devices []Readable) []string {
	return []string{""} // TODO
}
