package jsonint

import (
	"encoding/json"
	"math"
	"testing"
)

func TestIntPositiveControls(t *testing.T) {
	cases := []struct {
		v    interface{}
		want int
	}{
		{float64(3), 3},
		{float64(-7), -7},
		{float64(0), 0},
		{int(42), 42},
		{int64(-42), -42},
		{json.Number("17"), 17},
		{json.Number("17.0"), 17},
		{json.Number("1e2"), 100},
		{"23", 23},
		{"-23", -23},
	}
	for _, tc := range cases {
		got, err := Int(tc.v)
		if err != nil || got != tc.want {
			t.Errorf("Int(%#v) = %d, %v; want %d, nil", tc.v, got, err, tc.want)
		}
	}
}

// The regression this package exists for: fractional tool-call numbers
// must not silently truncate onto a different line/cell/limit.
func TestIntRejectsFractional(t *testing.T) {
	for _, v := range []interface{}{
		float64(3.9), float64(-1.1), float64(0.5),
		json.Number("3.9"), json.Number("-0.5"),
	} {
		if got, err := Int(v); err == nil {
			t.Errorf("Int(%#v) = %d, nil; want error", v, got)
		}
	}
}

func TestIntRejectsOutOfRangeAndNonFinite(t *testing.T) {
	for _, v := range []interface{}{
		float64(1e30), float64(-1e30),
		math.NaN(), math.Inf(1), math.Inf(-1),
		json.Number("99999999999999999999999999"),
	} {
		if got, err := Int(v); err == nil {
			t.Errorf("Int(%#v) = %d, nil; want error", v, got)
		}
	}
}

func TestIntRejectsOtherTypes(t *testing.T) {
	for _, v := range []interface{}{nil, true, "abc", "3.9", []interface{}{3}} {
		if got, err := Int(v); err == nil {
			t.Errorf("Int(%#v) = %d, nil; want error", v, got)
		}
	}
}

func TestIsInteger(t *testing.T) {
	for _, v := range []interface{}{
		float64(3), float64(-3), float64(1e30),
		int(3), int64(3), json.Number("3"), json.Number("3.0"),
	} {
		if !IsInteger(v) {
			t.Errorf("IsInteger(%#v) = false; want true", v)
		}
	}
	for _, v := range []interface{}{
		float64(3.5), math.NaN(), math.Inf(1),
		"3", nil, true, json.Number("3.5"),
	} {
		if IsInteger(v) {
			t.Errorf("IsInteger(%#v) = true; want false", v)
		}
	}
}
