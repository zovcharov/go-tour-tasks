package task2

import "testing"

func TestParsePositiveInt(t *testing.T) {
	cases := []struct {
		s      string
		want   int
		wantErr string
	}{
		{"42", 42, ""},
		{"1", 1, ""},
		{"abc", 0, `cannot parse "abc": not a number`},
		{"0", 0, `cannot parse "0": must be positive`},
		{"-5", 0, `cannot parse "-5": must be positive`},
		{"", 0, `cannot parse "": not a number`},
		{"3.14", 0, `cannot parse "3.14": not a number`},
	}
	for _, c := range cases {
		got, err := ParsePositiveInt(c.s)
		if c.wantErr == "" {
			if err != nil || got != c.want {
				t.Errorf("ParsePositiveInt(%q) = (%d, %v)", c.s, got, err)
			}
		} else {
			if err == nil {
				t.Errorf("ParsePositiveInt(%q) без ошибки", c.s)
			} else if err.Error() != c.wantErr {
				t.Errorf("Error() = %q, want %q", err.Error(), c.wantErr)
			}
			if _, ok := err.(*ParseError); !ok {
				t.Errorf("тип ошибки = %T", err)
			}
		}
	}
}

func TestParseBoolStrict(t *testing.T) {
	cases := []struct {
		s      string
		want   bool
		wantErr string
	}{
		{"true", true, ""},
		{"1", true, ""},
		{"false", false, ""},
		{"0", false, ""},
		{"TRUE", false, `cannot parse "TRUE": not a bool`},
		{"yes", false, `cannot parse "yes": not a bool`},
		{"", false, `cannot parse "": not a bool`},
	}
	for _, c := range cases {
		got, err := ParseBoolStrict(c.s)
		if c.wantErr == "" {
			if err != nil || got != c.want {
				t.Errorf("ParseBoolStrict(%q) = (%v, %v)", c.s, got, err)
			}
		} else {
			if err == nil || err.Error() != c.wantErr {
				t.Errorf("ParseBoolStrict(%q) err = %v", c.s, err)
			}
		}
	}
}
