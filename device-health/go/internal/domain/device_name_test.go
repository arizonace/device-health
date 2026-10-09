package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewDeviceName_ValidNames_Succeed(t *testing.T) {
	// The string is the case name for the valid cases.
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
		t.Run(c, func(t *testing.T) {
			n, err := NewDeviceName(c)
			if err != nil {
				t.Fatalf("NewDeviceName returned unexpected error %v for %q.", err, c)
			}
			if c != n.String() {
				t.Fatalf("NewDeviceName name changed from %q to %q.", c, n.String())
			}
			n, err = NewStationName(c)
			if err != nil {
				t.Fatalf("NewStationName returned unexpected error %v for %q.", err, c)
			}
			if c != n.String() {
				t.Fatalf("NewStationName name changed from %q to %q.", c, n.String())
			}
		})
	}
}

func TestNewDeviceName_InvalidName_ReturnsError(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"internal spaces", "has spaces"},
		{"bang character", "has!bang"},
		{"trailing space", "trailing-space "},
		{"leading space", " leading-space"},
		{"leading and trailing space", " leading-and-trailing-space "},
		{"internal newline", "has\nnewline"},
		{"trailing newline", "trailing-newline\n"},
		{"leading newline", "\nleading-newline"},
		{"leading dash", "-bad-start"},
		{"leading underscore", "_bad_start"},
		{"leading caret", "^regex"},
		{"trailing dollar", "regex$"},
		{"caret and dollar", "^regex$"},
		{"open bracket", "bad[char"},
		{"close bracket", "bad]char"},
		{"open paren", "bad(char"},
		{"close paren", "bad)char"},
		{"ampersand", "bad&char"},
		{"period", "bad.char"},
		{"comma", "bad,char"},
		{"wrapped single quotes", "'nice'"},
		{"internal single quote", "nice's"},
		{"leading single quote", "'nice"},
		{"trailing single quote", "nice'"},
		{"internal single quotes", "n'ic'e"},
		{"wrapped double quotes", "\"nice\""},
		{"internal double quotes", "n\"ic\"e"},
		{"leading double quote", "\"nice"},
		{"trailing double quote", "nice\""},
		{"internal double quote", "ni\"ce"},
		{"65 characters", strings.Repeat("a", 65)},
		{"99 characters", strings.Repeat("a", 99)},
		{"65 character descriptive name", "long-name-that-is-sixty-five-characters-which-is-too-much-xxxxxxx"},
		{"way too long descriptive name", "way-too-long-name-that-exceeds-the-sixty-four-character-limit-xxxxxxxxxxxxxxxxxxxx"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewDeviceName(c.input)
			if !errors.Is(err, ErrInvalidDeviceName) {
				t.Fatalf("NewDeviceName(%q) did not return ErrInvalidDeviceName, got %v.", c.input, err)
			}
			_, err = NewStationName(c.input)
			if !errors.Is(err, ErrInvalidStationIdentifier) {
				t.Fatalf("NewStationName(%q) did not return ErrInvalidStationIdentifier, got %v.", c.input, err)
			}
		})
	}
}
