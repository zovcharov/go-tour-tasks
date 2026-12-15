package task3

import "testing"

func TestGreeting(t *testing.T) {
	cases := []struct {
		u    User
		want string
	}{
		{User{"Анна", 25}, "Привет, Анна!"},
		{User{"", 0}, "Привет, !"},
		{User{"Bob", 99}, "Привет, Bob!"},
	}
	for _, c := range cases {
		if got := Greeting(c.u); got != c.want {
			t.Errorf("Greeting(%v) = %q, want %q", c.u, got, c.want)
		}
	}
}

func TestIsAdult(t *testing.T) {
	cases := []struct {
		age  int
		want bool
	}{
		{17, false},
		{18, true},
		{65, true},
		{0, false},
	}
	for _, c := range cases {
		if got := IsAdult(User{"x", c.age}); got != c.want {
			t.Errorf("IsAdult(age=%d) = %v, want %v", c.age, got, c.want)
		}
	}
}

func TestCanDrink(t *testing.T) {
	cases := []struct {
		age  int
		want bool
	}{
		{20, false},
		{21, true},
		{30, true},
	}
	for _, c := range cases {
		if got := CanDrink(User{"x", c.age}); got != c.want {
			t.Errorf("CanDrink(age=%d) = %v, want %v", c.age, got, c.want)
		}
	}
}
