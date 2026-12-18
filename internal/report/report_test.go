package report

import "testing"

func TestTitleAndBullets(t *testing.T) {
	got := New().
		Title("Bootstrap Graph").
		Bulletf("%s", "first stage").
		Bulletf("%s: %s", "key", "value").
		String()
	want := "# Bootstrap Graph\n\n- first stage\n- key: value\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHeadingsAndBlankLines(t *testing.T) {
	got := New().
		Heading(2, "Workspace Context").
		Bulletf("**Source Root**: `%s`", "/src").
		Blank().
		Heading(3, "File Counts").
		Bulletf("Go files: %d", 42).
		String()
	want := "## Workspace Context\n\n" +
		"- **Source Root**: `/src`\n" +
		"\n### File Counts\n\n" +
		"- Go files: 42\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHeadingLevelIsClamped(t *testing.T) {
	if got := New().Heading(0, "Low").String(); got != "# Low\n\n" {
		t.Errorf("level 0: got %q, want %q", got, "# Low\n\n")
	}
	if got := New().Heading(9, "Deep").String(); got != "###### Deep\n\n" {
		t.Errorf("level 9: got %q, want %q", got, "###### Deep\n\n")
	}
}

func TestLabelLines(t *testing.T) {
	got := New().
		Linef("Objective: %s", "ship it").
		Linef("Status:    %s", "active").
		Linef("Budget:    %d / %d tokens used", 10, 100).
		String()
	want := "Objective: ship it\nStatus:    active\nBudget:    10 / 100 tokens used\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEmptyBuilderAndBlank(t *testing.T) {
	if got := New().String(); got != "" {
		t.Errorf("empty builder: got %q, want empty", got)
	}
	got := New().Title("Tool Pool").Bulletf("Tool Count: %d", 0).Blank().
		Linef("No tools in pool.").String()
	want := "# Tool Pool\n\n- Tool Count: 0\n\nNo tools in pool.\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPercentSignsInTextSurvive(t *testing.T) {
	got := New().Bulletf("%s", "100% done").Linef("%s", "50%").String()
	want := "- 100% done\n50%\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
