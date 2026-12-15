package task5

import "testing"

func TestTrafficLight(t *testing.T) {
	tl := TrafficLight()
	want := []string{"red", "green", "yellow", "red", "green", "yellow", "red"}
	for i, w := range want {
		if got := tl(); got != w {
			t.Errorf("шаг %d: %q, want %q", i, got, w)
		}
	}
}

func TestTrafficLightIndependent(t *testing.T) {
	a := TrafficLight()
	b := TrafficLight()
	a()
	a()
	if got := b(); got != "red" {
		t.Errorf("независимый светофор: %q", got)
	}
}

func TestStepCounter(t *testing.T) {
	c := StepCounter(10, 5)
	want := []int{10, 15, 20, 25}
	for i, w := range want {
		if got := c(); got != w {
			t.Errorf("шаг %d: %d, want %d", i, got, w)
		}
	}
}

func TestStepCounterNegative(t *testing.T) {
	c := StepCounter(100, -10)
	want := []int{100, 90, 80}
	for i, w := range want {
		if got := c(); got != w {
			t.Errorf("шаг %d: %d, want %d", i, got, w)
		}
	}
}

func TestStepCounterZero(t *testing.T) {
	c := StepCounter(7, 0)
	for i := 0; i < 3; i++ {
		if got := c(); got != 7 {
			t.Errorf("шаг %d: %d, want 7", i, got)
		}
	}
}
