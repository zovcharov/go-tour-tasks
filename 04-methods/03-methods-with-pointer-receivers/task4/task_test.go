package task4

import "testing"

func TestNewThermostat(t *testing.T) {
	cases := []struct{ in, want float64 }{
		{20, 20},
		{5, 10},  // зажато снизу
		{50, 30}, // зажато сверху
		{10, 10},
		{30, 30},
	}
	for _, c := range cases {
		if got := NewThermostat(c.in).Temp(); got != c.want {
			t.Errorf("NewThermostat(%v).Temp() = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestSet(t *testing.T) {
	th := NewThermostat(20)
	if !th.Set(25) || th.Temp() != 25 {
		t.Errorf("Set(25): %v", th.Temp())
	}
	if th.Set(35) || th.Temp() != 25 {
		t.Error("Set(35) прошёл")
	}
	if th.Set(5) || th.Temp() != 25 {
		t.Error("Set(5) прошёл")
	}
	if !th.Set(10) || !th.Set(30) {
		t.Error("границы диапазона должны быть валидны")
	}
}

func TestRaiseLower(t *testing.T) {
	th := NewThermostat(20)
	th.Raise(5)
	if th.Temp() != 25 {
		t.Errorf("после Raise(5): %v", th.Temp())
	}
	th.Raise(100)
	if th.Temp() != 30 {
		t.Errorf("после Raise(100): %v, want 30", th.Temp())
	}
	th.Lower(15)
	if th.Temp() != 15 {
		t.Errorf("после Lower(15): %v", th.Temp())
	}
	th.Lower(100)
	if th.Temp() != 10 {
		t.Errorf("после Lower(100): %v, want 10", th.Temp())
	}
}
