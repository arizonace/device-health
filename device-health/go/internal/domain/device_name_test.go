package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewDeviceName_OddNames_Succeed(t *testing.T) {
	cases := []string{
		"boiler-01", "01-boiler",
		"a", "A", "1", "0_", "0-",
		"in-middle", "in_middle", "at-end-", "at_end_",
		"many---dashes", "many___bars", "many---dashes---", "many-_-_-_-bars-_-_-_",
		"camelCase", "PascalCase", "Upper_Snake", "UPPER-CASE",
		strings.Repeat("a", 63), strings.Repeat("b", 64),
		"long-name-that-is-sixty-three-characters-which-is-okay-xxxxxxxx",
		"long-name-that-is-exactly-the-sixty-four-character-limit-xxxxxxx"}

	for _, c := range cases {
		n, err := NewDeviceName(c)
		if err != nil {
			t.Fatalf("NewDeviceName returned unexpected error %v for '%v'.", err, c)
		}
		if c != n.String() {
			t.Fatalf("NewDeviceName name changed from '%v' to '%v'.", c, n.String())
		}
	}
}

func TestNewDeviceName_InvalidName_ReturnsError(t *testing.T) {
	cases := []string{"", "has spaces", "has!bang",
		"trailing-space ", " leading-space", " leading-and-trailing-space ",
		"has\nnewline", "trailing-newline\n", "\nleading-newline",
		"-bad-start", "_bad_start",
		"^regex", "regex$", "^regex$",
		"bad[char", "bad]char", "bad(char", "bad)char", "bad&char", "bad.char", "bad,char",
		"'nice'", "nice's", "'nice", "nice'", "n'ic'e",
		"\"nice\"", "n\"ic\"e", "\"nice", "nice\"", "ni\"ce",
		strings.Repeat("a", 65), strings.Repeat("a", 99),
		"long-name-that-is-sixty-five-characters-which-is-too-much-xxxxxxx",
		"way-too-long-name-that-exceeds-the-sixty-four-character-limit-xxxxxxxxxxxxxxxxxxxx"}
	for _, c := range cases {
		_, err := NewDeviceName(c)
		if !errors.Is(err, ErrInvalidDeviceName) {
			t.Fatal("NewDeviceName did not return expected error.")
		}
	}
}
