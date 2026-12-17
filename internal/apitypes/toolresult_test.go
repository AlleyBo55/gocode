package apitypes

import "testing"

func TestToolResultConstructorsPairOutputWithIsError(t *testing.T) {
	if got, want := OKResult("done"), (ToolResult{Output: "done"}); got != want {
		t.Errorf("OKResult = %+v, want %+v", got, want)
	}
	if got, want := ErrorResult("boom"), (ToolResult{Output: "boom", IsError: true}); got != want {
		t.Errorf("ErrorResult = %+v, want %+v", got, want)
	}
	if got, want := ErrorResultFor("tu_1", "denied"), (ToolResult{ToolUseID: "tu_1", Output: "denied", IsError: true}); got != want {
		t.Errorf("ErrorResultFor = %+v, want %+v", got, want)
	}
	// Positive control: same output, opposite verdicts stay distinct.
	if OKResult("x") == ErrorResult("x") {
		t.Error("OKResult and ErrorResult must differ in IsError")
	}
}
