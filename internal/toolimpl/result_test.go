package toolimpl

import "testing"

func TestResultConstructorsPairSuccessWithFields(t *testing.T) {
	if got, want := OK("done"), (ToolResult{Success: true, Output: "done"}); got != want {
		t.Errorf("OK = %+v, want %+v", got, want)
	}
	if got, want := Fail("boom"), (ToolResult{Success: false, Error: "boom"}); got != want {
		t.Errorf("Fail = %+v, want %+v", got, want)
	}
	if got, want := FailWithOutput("partial", "timed out"), (ToolResult{Success: false, Output: "partial", Error: "timed out"}); got != want {
		t.Errorf("FailWithOutput = %+v, want %+v", got, want)
	}
	// Positive controls: the zero-ish shapes stay distinct, so a success
	// with empty output is not a failure and vice versa.
	if OK("") == Fail("") {
		t.Error("OK(\"\") and Fail(\"\") must differ in Success")
	}
	if FailWithOutput("", "x") != Fail("x") {
		t.Error("FailWithOutput with no output should equal Fail")
	}
}
