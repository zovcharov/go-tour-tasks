package task3

import "testing"

func TestStatusText(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{200, "OK"},
		{404, "Not Found"},
		{500, "Internal Server Error"},
		{301, "Moved Permanently"},
		{403, "Forbidden"},
		{418, "Unknown"},
		{0, "Unknown"},
	}
	for _, c := range cases {
		if got := StatusText(c.code); got != c.want {
			t.Errorf("StatusText(%d) = %q, want %q", c.code, got, c.want)
		}
	}
}

func TestCurrencySymbol(t *testing.T) {
	cases := []struct {
		code string
		want string
	}{
		{"USD", "$"},
		{"EUR", "€"},
		{"RUB", "₽"},
		{"GBP", "£"},
		{"JPY", "?"},
		{"", "?"},
	}
	for _, c := range cases {
		if got := CurrencySymbol(c.code); got != c.want {
			t.Errorf("CurrencySymbol(%q) = %q, want %q", c.code, got, c.want)
		}
	}
}
