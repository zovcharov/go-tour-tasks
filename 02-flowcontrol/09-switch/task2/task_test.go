package task2

import "testing"

func TestVowelOrConsonant(t *testing.T) {
	cases := []struct {
		ch   byte
		want string
	}{
		{'a', "vowel"},
		{'e', "vowel"},
		{'i', "vowel"},
		{'o', "vowel"},
		{'u', "vowel"},
		{'b', "consonant"},
		{'z', "consonant"},
		{'q', "consonant"},
		{'A', "not a letter"},
		{'1', "not a letter"},
		{' ', "not a letter"},
		{0, "not a letter"},
	}
	for _, c := range cases {
		if got := VowelOrConsonant(c.ch); got != c.want {
			t.Errorf("VowelOrConsonant(%q) = %q, want %q", c.ch, got, c.want)
		}
	}
}
