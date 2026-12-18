package deferred

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Deferred init runs after the trust gate: a trusted workspace runs every
// step, an untrusted one runs none. (internal/setup's old duplicate of
// RunDeferredInit reported every step true even when untrusted.)
func TestRunDeferredInitGatesOnTrust(t *testing.T) {
	trusted := RunDeferredInit(true)
	wantTrusted := DeferredInitResult{
		Trusted: true, PluginInit: true, SkillInit: true,
		MCPPrefetch: true, SessionHooks: true,
	}
	if trusted != wantTrusted {
		t.Errorf("RunDeferredInit(true) = %+v, want %+v", trusted, wantTrusted)
	}

	untrusted := RunDeferredInit(false)
	wantUntrusted := DeferredInitResult{Trusted: false}
	if untrusted != wantUntrusted {
		t.Errorf("RunDeferredInit(false) = %+v, want %+v (no step runs untrusted)", untrusted, wantUntrusted)
	}
}

func TestAsLinesReportsEveryStepInOrder(t *testing.T) {
	d := DeferredInitResult{Trusted: true, PluginInit: true, MCPPrefetch: true}
	want := []string{
		"- plugin_init=true",
		"- skill_init=false",
		"- mcp_prefetch=true",
		"- session_hooks=false",
	}
	if got := d.AsLines(); !reflect.DeepEqual(got, want) {
		t.Errorf("AsLines() = %q, want %q", got, want)
	}
}

// The step table and the struct must name the same steps: every AsLines name
// is a JSON field of DeferredInitResult, in struct order, with no extras.
func TestInitStepsMatchStructFields(t *testing.T) {
	data, err := json.Marshal(DeferredInitResult{Error: "x"})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, step := range initSteps {
		if _, ok := fields[step.name]; !ok {
			t.Errorf("initSteps names %q, which is not a JSON field of DeferredInitResult", step.name)
		}
	}
	// trusted + error are the only non-step fields.
	if len(fields) != len(initSteps)+2 {
		t.Errorf("DeferredInitResult has %d JSON fields, want %d steps + trusted + error", len(fields), len(initSteps))
	}
	// Each step's set/get pair must address the same field.
	for _, step := range initSteps {
		var d DeferredInitResult
		if step.get(d) {
			t.Errorf("step %q reads true on a zero result", step.name)
		}
		step.set(&d, true)
		if !step.get(d) {
			t.Errorf("step %q set(true) does not read back true", step.name)
		}
		step.set(&d, false)
		if step.get(d) {
			t.Errorf("step %q set(false) does not read back false", step.name)
		}
	}
}
