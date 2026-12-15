package task5

import "testing"

func TestStatusString(t *testing.T) {
	cases := []struct {
		s    Status
		want string
	}{
		{StatusOK, "OK"},
		{StatusDegraded, "DEGRADED"},
		{StatusDown, "DOWN"},
		{Status(99), "UNKNOWN"},
		{Status(-1), "UNKNOWN"},
	}
	for _, c := range cases {
		if got := c.s.String(); got != c.want {
			t.Errorf("Status(%d).String() = %q, want %q", c.s, got, c.want)
		}
	}
}

func TestServiceString(t *testing.T) {
	s := Service{"api", StatusOK}
	if got := s.String(); got != "[OK] api" {
		t.Errorf("Service.String = %q", got)
	}
	s2 := Service{"db", StatusDown}
	if got := s2.String(); got != "[DOWN] db" {
		t.Errorf("Service.String = %q", got)
	}
}

func TestDashboardString(t *testing.T) {
	d := Dashboard{
		Title: "prod",
		Services: []Service{
			{"api", StatusOK},
			{"db", StatusDown},
		},
	}
	want := "Dashboard 'prod':\n  [OK] api\n  [DOWN] db"
	if got := d.String(); got != want {
		t.Errorf("Dashboard.String = %q, want %q", got, want)
	}
	empty := Dashboard{Title: "empty"}
	if got := empty.String(); got != "Dashboard 'empty': (no services)" {
		t.Errorf("пустой Dashboard = %q", got)
	}
}
