package task4

import "testing"

func TestNewUser(t *testing.T) {
	u := NewUser("Анна", 25)
	if u == nil {
		t.Fatal("NewUser вернул nil")
	}
	if u.Name != "Анна" || u.Age != 25 {
		t.Errorf("NewUser = %+v", u)
	}
}

func TestNewUserNegativeAge(t *testing.T) {
	u := NewUser("Bob", -5)
	if u.Age != 0 {
		t.Errorf("возраст должен быть 0, получили %d", u.Age)
	}
}

func TestRename(t *testing.T) {
	u := NewUser("old", 1)
	Rename(u, "new")
	if u.Name != "new" {
		t.Errorf("после Rename: %q", u.Name)
	}
	Rename(nil, "x")
}

func TestBirthday(t *testing.T) {
	u := NewUser("a", 30)
	Birthday(u)
	Birthday(u)
	if u.Age != 32 {
		t.Errorf("после двух Birthday: %d, want 32", u.Age)
	}
	Birthday(nil)
}
