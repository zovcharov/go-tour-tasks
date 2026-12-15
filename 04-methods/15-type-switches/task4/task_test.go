package task4

import "testing"

func TestExecute(t *testing.T) {
	cases := []struct {
		cmd  Cmd
		want string
	}{
		{PrintCmd{"hello"}, "hello"},
		{AddCmd{2, 3}, "sum: 5"},
		{AddCmd{-1, 1}, "sum: 0"},
		{SleepCmd{100}, "sleep 100ms"},
		{UnknownCmd{}, "unsupported"},
	}
	for _, c := range cases {
		if got := Execute(c.cmd); got != c.want {
			t.Errorf("Execute(%T) = %q, want %q", c.cmd, got, c.want)
		}
	}
}

func TestExecuteBatch(t *testing.T) {
	cmds := []Cmd{
		PrintCmd{"start"},
		AddCmd{1, 2},
		SleepCmd{50},
	}
	want := []string{"start", "sum: 3", "sleep 50ms"}
	for i, cmd := range cmds {
		if got := Execute(cmd); got != want[i] {
			t.Errorf("cmds[%d] = %q, want %q", i, got, want[i])
		}
	}
}
