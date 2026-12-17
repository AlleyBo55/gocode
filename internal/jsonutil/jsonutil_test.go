package jsonutil

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMarshalIndentUsesTwoSpaceIndent(t *testing.T) {
	data, err := MarshalIndent(map[string]interface{}{
		"name":   "gocode",
		"nested": map[string]interface{}{"count": 2},
	})
	if err != nil {
		t.Fatalf("MarshalIndent: %v", err)
	}
	want := "{\n  \"name\": \"gocode\",\n  \"nested\": {\n    \"count\": 2\n  }\n}"
	if string(data) != want {
		t.Errorf("MarshalIndent = %q, want %q", data, want)
	}
	// Positive control: the one-space indent the notebook serializer used
	// to hand-write must NOT come back - that drift is what this helper
	// exists to remove.
	if strings.Contains(string(data), "\n \"name\"") {
		t.Errorf("MarshalIndent used a one-space indent: %q", data)
	}
}

func TestMarshalIndentMatchesHandWrittenCall(t *testing.T) {
	values := []interface{}{
		nil,
		"plain",
		42,
		[]string{"a", "b"},
		map[string]interface{}{"ok": true, "items": []int{1, 2, 3}},
		struct {
			Name string `json:"name"`
		}{Name: "session"},
	}
	for _, v := range values {
		got, gotErr := MarshalIndent(v)
		want, wantErr := json.MarshalIndent(v, "", "  ")
		if (gotErr == nil) != (wantErr == nil) {
			t.Errorf("MarshalIndent(%#v) error = %v, hand-written error = %v", v, gotErr, wantErr)
		}
		if string(got) != string(want) {
			t.Errorf("MarshalIndent(%#v) = %q, hand-written = %q", v, got, want)
		}
	}
}

func TestMarshalIndentReportsUnmarshalable(t *testing.T) {
	if _, err := MarshalIndent(make(chan int)); err == nil {
		t.Error("MarshalIndent(chan) = nil error, want the encoding/json error")
	}
}
