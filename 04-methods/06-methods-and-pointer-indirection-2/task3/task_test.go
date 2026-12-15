package task3

import "testing"

func TestPerson(t *testing.T) {
	p := NewPerson("Анна", 25)
	if p.Name() != "Анна" || p.Age() != 25 {
		t.Errorf("Person = %s %d", p.Name(), p.Age())
	}
	if !p.IsAdult() {
		t.Error("25 лет — взрослый")
	}

	p.SetName("Мария")
	if p.Name() != "Мария" {
		t.Errorf("после SetName: %q", p.Name())
	}
	if !p.SetAge(30) || p.Age() != 30 {
		t.Errorf("SetAge(30): %d", p.Age())
	}
	if p.SetAge(-5) {
		t.Error("SetAge(-5) = true")
	}
	if p.Age() != 30 {
		t.Errorf("возраст изменился при ошибке: %d", p.Age())
	}
}

func TestBirthday(t *testing.T) {
	p := NewPerson("kid", 10)
	p.Birthday()
	p.Birthday()
	if p.Age() != 12 {
		t.Errorf("после двух Birthday: %d", p.Age())
	}
	if p.IsAdult() {
		t.Error("12 лет — не взрослый")
	}
}
