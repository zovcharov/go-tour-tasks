package task3

import "testing"

func TestEmailValid(t *testing.T) {
	cases := []struct {
		e    Email
		want bool
	}{
		{"a@b.com", true},
		{"user@example.com", true},
		{"@b.com", false},
		{"a@", false},
		{"", false},
		{"ab.com", false},
		{"a@b@c", true}, // по нашему правилу — валиден (есть '@' не по краям)
	}
	for _, c := range cases {
		if got := c.e.Valid(); got != c.want {
			t.Errorf("Email(%q).Valid() = %v, want %v", c.e, got, c.want)
		}
	}
}

func TestAgeValid(t *testing.T) {
	cases := []struct {
		a    Age
		want bool
	}{
		{0, true},
		{25, true},
		{150, true},
		{151, false},
		{-1, false},
	}
	for _, c := range cases {
		if got := c.a.Valid(); got != c.want {
			t.Errorf("Age(%d).Valid() = %v", c.a, got)
		}
	}
}

func TestPasswordValid(t *testing.T) {
	cases := []struct {
		p    Password
		want bool
	}{
		{"12345678", true},
		{"1234567", false},
		{"", false},
		{"verylongpassword", true},
	}
	for _, c := range cases {
		if got := c.p.Valid(); got != c.want {
			t.Errorf("Password(%q).Valid() = %v", c.p, got)
		}
	}
}

func TestValidateAll(t *testing.T) {
	good := []Validatable{Email("a@b.c"), Age(30), Password("12345678")}
	if !ValidateAll(good) {
		t.Error("ValidateAll(валидные) = false")
	}
	bad := []Validatable{Email("a@b.c"), Age(200)}
	if ValidateAll(bad) {
		t.Error("ValidateAll(невалидные) = true")
	}
	if !ValidateAll(nil) {
		t.Error("ValidateAll(nil) = false")
	}
	inv := InvalidItems(bad)
	if len(inv) != 1 {
		t.Errorf("InvalidItems = %v", inv)
	}
	if got := InvalidItems(good); len(got) != 0 {
		t.Errorf("InvalidItems(валидные) = %v", got)
	}
}
