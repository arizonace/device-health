package config

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestConfigParser_FloatValues(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		want    float64
		wantErr error
	}{
		{"empty", "", 0, strconv.ErrSyntax},
		{"ws", " ", 0, strconv.ErrSyntax},
		{"minus", "-", 0, strconv.ErrSyntax},
		{"text NaN", "NaN", math.NaN(), nil},
		{"text Inf", "Inf", math.Inf(1), nil},
		{"text -Inf", "-Inf", math.Inf(-1), nil},
		{"literal Max", "1.7976931348623157e+308", math.MaxFloat64, nil},
		{"literal negative Max", "-1.7976931348623157e+308", -math.MaxFloat64, nil},
		{"zero", "0", 0, nil},
		{"leading space zero", " 0", 0, strconv.ErrSyntax},
		{"leading zero-zero", "00", 0, nil},
		{"leading space zero-zero", " 00", 0, strconv.ErrSyntax},
		{"leading zero-100.10", "0100.10", 100.1, nil},
		{"leading zero-900.10", "0900.10", 900.1, nil},
		{"negative leading zero 100.10", "-0100.10", -100.1, nil},
		{"negative leading zero 900.10", "-0900.10", -900.1, nil},
		{"leading space negative leading zero 100.10", " -0100.10", 100.1, strconv.ErrSyntax},
		{"leading space negative leading zero 900.10", " -0900.10", 900.1, strconv.ErrSyntax},
		{"zero.zero", "0.0", 0, nil},
		{"leading space negative zero.zero", " -0.0", 0, strconv.ErrSyntax},
		{"trailing dot", "0.", 0, nil},
		{"leading dot", ".0", 0, nil},
		{"bracing dots", ".0.", 0, strconv.ErrSyntax},
		{"negative-zero", "-0", 0, nil},
		{"negative-zero.zero", "-0.0", 0, nil},
		{"negative-trailing dot", "-0.", 0, nil},
		{"negative-leading dot", "-.0", 0, nil},
		{"negative ws zero", "- 0", 0, strconv.ErrSyntax},
		{"negative ws zero.zero", "- 0.0", 0, strconv.ErrSyntax},
		{"negative ws trailing dot", "- 0.", 0, strconv.ErrSyntax},
		{"negative ws leading dot", "- .0", 0, strconv.ErrSyntax},
		{"61 zeros after", "0.00000000000000000000000000000000000000000000000000000000000001", 0.00000000000000000000000000000000000000000000000000000000000001, nil},
		{"62 dps", "0.12345678912345678912345678912345678912345678913245674891234567", 0.12345678912345678, nil},
		{"Different after 17 dp", "0.123456789123456789123456789123456789123456789132456748912345678912345678912345678912345678912345678913245674891234567", 0.1234567891234567899, nil},
		{"Different after 17 dp", "123456789123456789123456789123456789123456789132456748912345678912345678912345678912345678912345678913245674891234567", 123456789123456789123456789123456789123456789132456748912345678912345678912345678912345678912345678913245674891234567, nil},
		{"text NAN", "NAN", math.NaN(), nil},
		{"text INFINITY", "INFINITY", math.Inf(1), nil},
		{"text -INFINITY", "-INFINITY", math.Inf(-1), nil},
		{"text -INFINITE", "-INFINITY", math.Inf(-1), nil},
		{"text ZERO", "ZERO", 0, strconv.ErrSyntax},
		{"1E10", "1E10", 1e10, nil},
		{"1e10", "1e10", 1e10, nil},
		{"1e-10", "1e-10", 1e-10, nil},
		{"-1e10", "-1e10", -1e10, nil},
		{"-1e-10", "-1e-10", -1e-10, nil},
		{"1e309", "1e309", 0, strconv.ErrRange},
		{"-1e309", "-1e309", 0, strconv.ErrRange},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := strconv.ParseFloat(c.value, 64)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Unexpected error '%v' instead of '%v'", err, c.wantErr)
			}
			if c.wantErr == nil {
				if math.IsNaN(c.want) {
					if !math.IsNaN(actual) {
						t.Errorf("Unexpected non-NaN value '%v' instead of '%v'", c.want, actual)
					}
				} else if c.want != actual {
					t.Errorf("Unexpected value '%v' instead of '%v'", actual, c.want)
				}
			}
		})
	}
}

func TestConfigParser_IntegerValues(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		want    int
		wantErr error
	}{
		{"empty", "", 0, strconv.ErrSyntax},
		{"ws", " ", 0, strconv.ErrSyntax},
		{"minus", "-", 0, strconv.ErrSyntax},
		{"zero", "0", 0, nil},
		{"leading space zero", " 0", 0, strconv.ErrSyntax},
		{"leading space negative zero", " -0", 0, strconv.ErrSyntax},
		{"float zero", "0.0", 0, strconv.ErrSyntax},
		{"negative zero", "-0", 0, nil},
		{"negative float zero", "-0.0", 0, strconv.ErrSyntax},
		{"negative-1", "-1", -1, nil},
		{"leading space negative-1", " -1", -1, strconv.ErrSyntax},
		{"negative-01", "-01", -1, nil},
		{"leading space negative-01", " -01", -1, strconv.ErrSyntax},
		{"negative ws 1", "- 1", 0, strconv.ErrSyntax},
		{"literal Max ", "9223372036854775807", math.MaxInt, nil},
		{"overflow Max", "9223372036854775808", 0, strconv.ErrRange},
		{"literal Min ", "-9223372036854775808", math.MinInt, nil},
		{"overflow Min", "-9223372036854775809", 0, strconv.ErrRange},
		{"text ZERO", "ZERO", 0, strconv.ErrSyntax},
		{"leading zero-zero", "00", 0, nil},
		{"leading zero-100", "0100", 100, nil},
		{"leading zero-900", "0900", 900, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := strconv.Atoi(c.value)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Unexpected error '%v' instead of '%v'", err, c.wantErr)
			}
			if c.wantErr == nil {
				if c.want != actual {
					t.Errorf("Unexpected value '%v' instead of '%v'", actual, c.want)
				}
			}
		})
	}
}

func TestConfigParser_BoolValues(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		want    bool
		wantErr error
	}{
		{"empty", "", false, strconv.ErrSyntax},
		{"ws", " ", false, strconv.ErrSyntax},
		{"true", "true", true, nil},
		{"false", "false", false, nil},
		{"TRUE", "TRUE", true, nil},
		{"FALSE", "FALSE", false, nil},
		{"True", "True", true, nil},
		{"False", "False", false, nil},
		{"truE", "truE", true, strconv.ErrSyntax},
		{"falsE", "falsE", false, strconv.ErrSyntax},
		{"tRUe", "tRUe", true, strconv.ErrSyntax},
		{"fALSe", "fALSe", false, strconv.ErrSyntax},
		{"tRUE", "tRUE", true, strconv.ErrSyntax},
		{"fALSE", "fALSE", false, strconv.ErrSyntax},
		{"T", "T", true, nil},
		{"F", "F", false, nil},
		{"t", "t", true, nil},
		{"f", "f", false, nil},
		{".T.", ".T.", true, strconv.ErrSyntax},
		{".F.", ".F.", false, strconv.ErrSyntax},
		{".t.", ".t.", true, strconv.ErrSyntax},
		{".f.", ".f.", false, strconv.ErrSyntax},
		{"yes", "yes", false, strconv.ErrSyntax},
		{"no", "no", false, strconv.ErrSyntax},
		{"YES", "YES", false, strconv.ErrSyntax},
		{"NO", "NO", false, strconv.ErrSyntax},
		{"Yes", "Yes", false, strconv.ErrSyntax},
		{"No", "No", false, strconv.ErrSyntax},
		{"Y", "Yes", false, strconv.ErrSyntax},
		{"N", "No", false, strconv.ErrSyntax},
		{"0", "0", false, nil},
		{"1", "1", true, nil},
		{"-1", "-1", true, strconv.ErrSyntax},
		{"2", "2", true, strconv.ErrSyntax},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := strconv.ParseBool(c.value)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Unexpected error '%v' instead of '%v'", err, c.wantErr)
			}
			if c.wantErr == nil {
				if c.want != actual {
					t.Errorf("Unexpected value '%v' instead of '%v'", actual, c.want)
				}
			}
		})
	}
}
