// Package jsonint converts decoded JSON values to int.
//
// Every caller used to hand-roll the same type switch
// (`case float64: return int(n)`) and every copy silently truncated:
// a line_number of 3.9 became line 3, a cell_index of 1.9 became cell 1,
// an MCP limit of 2.9 became 2. A value too large for int (1e30 from a
// model-generated tool call) converted to an implementation-defined
// result instead of an error, and json.Number handling differed per
// copy (some propagated the parse error, one silently fell back to a
// default, the structured-output validator rejected integral values
// that overflow int even though JSON Schema calls them integers).
//
// Int is the one conversion: the value must be exactly integral and
// representable as an int, or it is an error. IsInteger answers the
// schema question ("is this JSON value an integer?") without the
// representability requirement.
package jsonint

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// Int converts a decoded JSON value (float64, json.Number, int, int64,
// or a decimal string) to int. Fractional, non-finite, and
// out-of-int-range values are errors, never truncations.
func Int(v interface{}) (int, error) {
	switch n := v.(type) {
	case int:
		return n, nil
	case int64:
		if int64(int(n)) != n {
			return 0, fmt.Errorf("value %d out of int range", n)
		}
		return int(n), nil
	case float64:
		return floatToInt(n)
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return Int(i)
		}
		f, err := n.Float64()
		if err != nil {
			return 0, fmt.Errorf("invalid number %q", string(n))
		}
		return floatToInt(f)
	case string:
		return strconv.Atoi(n)
	default:
		return 0, fmt.Errorf("cannot convert %T to int", v)
	}
}

func floatToInt(f float64) (int, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
		return 0, fmt.Errorf("value %v is not an integer", f)
	}
	// float64(math.MaxInt) rounds up to 2^(IntSize-1), so compare
	// against that power of two directly: valid f satisfies
	// -2^(IntSize-1) <= f < 2^(IntSize-1).
	limit := math.Ldexp(1, strconv.IntSize-1)
	if f < -limit || f >= limit {
		return 0, fmt.Errorf("value %v out of int range", f)
	}
	return int(f), nil
}

// IsInteger reports whether v is a JSON integer value: an integral
// float64/json.Number or a Go integer. Unlike Int it does not require
// the value to fit in an int, matching JSON Schema's "integer" type.
func IsInteger(v interface{}) bool {
	switch n := v.(type) {
	case int, int64:
		return true
	case float64:
		return !math.IsNaN(n) && !math.IsInf(n, 0) && n == math.Trunc(n)
	case json.Number:
		f, err := n.Float64()
		return err == nil && !math.IsInf(f, 0) && f == math.Trunc(f)
	default:
		return false
	}
}
