package task3

import "testing"

func TestAdminUser(t *testing.T) {
	got := AdminUser("root")
	want := User{Name: "root", Role: "admin", Age: 0}
	if got != want {
		t.Errorf("AdminUser = %+v, want %+v", got, want)
	}
}

func TestGuestUser(t *testing.T) {
	got := GuestUser()
	want := User{Name: "guest", Role: "guest", Age: 0}
	if got != want {
		t.Errorf("GuestUser = %+v, want %+v", got, want)
	}
}

func TestCustomUser(t *testing.T) {
	cases := []struct {
		name, role string
		age        int
		want       User
	}{
		{"ann", "editor", 30, User{"ann", "editor", 30}},
		{"bob", "", 20, User{"bob", "user", 20}},
		{"", "admin", 0, User{"", "admin", 0}},
	}
	for _, c := range cases {
		if got := CustomUser(c.name, c.role, c.age); got != c.want {
			t.Errorf("CustomUser(%q, %q, %d) = %+v, want %+v",
				c.name, c.role, c.age, got, c.want)
		}
	}
}
