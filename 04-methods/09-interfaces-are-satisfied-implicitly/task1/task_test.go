package task1

import (
	"math"
	"testing"
)

func TestCelsius(t *testing.T) {
	if got := Fahrenheit(32).Celsius(); math.Abs(got) > 1e-9 {
		t.Errorf("32F = %v C", got)
	}
	if got := Fahrenheit(212).Celsius(); math.Abs(got-100) > 1e-9 {
		t.Errorf("212F = %v C", got)
	}
	if got := Kelvin(273.15).Celsius(); math.Abs(got) > 1e-9 {
		t.Errorf("273.15K = %v C", got)
	}
}

func TestToCelsiusList(t *testing.T) {
	items := []Measurable{Fahrenheit(32), Kelvin(373.15), Fahrenheit(212)}
	got := ToCelsiusList(items)
	if len(got) != 3 {
		t.Fatalf("len = %d", len(got))
	}
	if math.Abs(got[0]) > 1e-9 || math.Abs(got[1]-100) > 1e-9 || math.Abs(got[2]-100) > 1e-9 {
		t.Errorf("ToCelsiusList = %v", got)
	}
	if got := ToCelsiusList(nil); len(got) != 0 {
		t.Errorf("ToCelsiusList(nil) = %v", got)
	}
}

func TestHottest(t *testing.T) {
	items := []Measurable{Fahrenheit(32), Kelvin(400), Fahrenheit(212)}
	got := Hottest(items)
	if got != Measurable(Kelvin(400)) {
		t.Errorf("Hottest = %v, want Kelvin(400)", got)
	}
	if Hottest(nil) != nil {
		t.Error("Hottest(nil) != nil")
	}
}
