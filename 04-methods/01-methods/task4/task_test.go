package task4

import "testing"

func TestGreet(t *testing.T) {
	u := User{"Анна", 25}
	if got := u.Greet(); got != "Привет, Анна!" {
		t.Errorf("Greet = %q", got)
	}
}

func TestIsAdult(t *testing.T) {
	cases := []struct {
		age  int
		want bool
	}{
		{17, false},
		{18, true},
		{99, true},
	}
	for _, c := range cases {
		u := User{"x", c.age}
		if got := u.IsAdult(); got != c.want {
			t.Errorf("IsAdult(%d) = %v", c.age, got)
		}
	}
}

func TestNextYear(t *testing.T) {
	u := User{"Bob", 30}
	older := u.NextYear()
	if older.Age != 31 || older.Name != "Bob" {
		t.Errorf("NextYear = %+v", older)
	}
	if u.Age != 30 {
		t.Error("NextYear изменил оригинал")
	}
}

func TestInitials(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Иван Петров", "ИП"},
		{"Анна", "А"},
		{"Anna Maria Smith", "AMS"},
		{"", ""},
		{"  петр  иванов ", "ПИ"},
	}
	for _, c := range cases {
		u := User{c.name, 0}
		if got := u.Initials(); got != c.want {
			t.Errorf("Initials(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
