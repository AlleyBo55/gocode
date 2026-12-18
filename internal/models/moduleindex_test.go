package models

import (
	"errors"
	"strings"
	"testing"
)

var errTestNotFound = errors.New("thing not found")

func testIndex() ModuleIndex {
	return NewModuleIndex([]PortingModule{
		{Name: "BashTool", Responsibility: "run shell", SourceHint: "tools/bash", Status: "mirrored"},
		{Name: "FileReadTool", Responsibility: "read files", SourceHint: "tools/read", Status: "mirrored"},
		{Name: "HelpCommand", Responsibility: "show help", SourceHint: "commands/help", Status: "mirrored"},
	})
}

func TestModuleIndexGetCaseInsensitive(t *testing.T) {
	idx := testIndex()
	mod, err := idx.Get("bashtool", errTestNotFound)
	if err != nil {
		t.Fatalf("Get(bashtool) error: %v", err)
	}
	if mod.Name != "BashTool" {
		t.Fatalf("Get(bashtool) = %q, want BashTool", mod.Name)
	}
	// Positive control: the returned pointer is the indexed module itself.
	if mod != &idx.Modules()[0] {
		t.Fatal("Get did not return a pointer into the indexed slice")
	}
}

func TestModuleIndexGetNotFoundWraps(t *testing.T) {
	idx := testIndex()
	mod, err := idx.Get("Nope", errTestNotFound)
	if mod != nil {
		t.Fatalf("Get(Nope) module = %v, want nil", mod)
	}
	if !errors.Is(err, errTestNotFound) {
		t.Fatalf("Get(Nope) error = %v, want wrapping errTestNotFound", err)
	}
	if err.Error() != "thing not found: Nope" {
		t.Fatalf("Get(Nope) error text = %q", err.Error())
	}
}

func TestModuleIndexDuplicateNameLaterWins(t *testing.T) {
	idx := NewModuleIndex([]PortingModule{
		{Name: "Dup", Responsibility: "first"},
		{Name: "dup", Responsibility: "second"},
	})
	mod, err := idx.Get("DUP", errTestNotFound)
	if err != nil {
		t.Fatalf("Get(DUP) error: %v", err)
	}
	if mod.Responsibility != "second" {
		t.Fatalf("duplicate lookup = %q, want the later module", mod.Responsibility)
	}
}

func TestModuleIndexFind(t *testing.T) {
	idx := testIndex()

	all := idx.Find("", 0)
	if len(all) != 3 {
		t.Fatalf("Find(\"\", 0) = %d modules, want 3", len(all))
	}
	// Empty-query results are a copy: mutating one must not touch the index.
	all[0].Name = "Mutated"
	if idx.Modules()[0].Name != "BashTool" {
		t.Fatal("Find(\"\", 0) did not return a copy")
	}

	limited := idx.Find("", 2)
	if len(limited) != 2 || limited[1].Name != "FileReadTool" {
		t.Fatalf("Find(\"\", 2) = %v", limited)
	}

	// Query matches name and source_hint, case-insensitively.
	byHint := idx.Find("TOOLS/", 0)
	if len(byHint) != 2 {
		t.Fatalf("Find(TOOLS/, 0) = %d modules, want 2", len(byHint))
	}
	byName := idx.Find("help", 0)
	if len(byName) != 1 || byName[0].Name != "HelpCommand" {
		t.Fatalf("Find(help, 0) = %v", byName)
	}
	capped := idx.Find("tool", 1)
	if len(capped) != 1 || capped[0].Name != "BashTool" {
		t.Fatalf("Find(tool, 1) = %v", capped)
	}
	if none := idx.Find("zzz", 0); none != nil {
		t.Fatalf("Find(zzz, 0) = %v, want nil", none)
	}
}

func TestModuleIndexRenderIndex(t *testing.T) {
	idx := testIndex()
	got := idx.RenderIndex("# Tool Index\n\n", "No tools found.\n", 0, "bash")
	want := "# Tool Index\n\n- **BashTool** — run shell (source: tools/bash)\n"
	if got != want {
		t.Fatalf("RenderIndex = %q, want %q", got, want)
	}
	empty := idx.RenderIndex("# Command Index\n\n", "No commands found.\n", 0, "zzz")
	if empty != "# Command Index\n\nNo commands found.\n" {
		t.Fatalf("RenderIndex empty = %q", empty)
	}
	if !strings.Contains(idx.RenderIndex("# Tool Index\n\n", "No tools found.\n", 1, ""), "BashTool") {
		t.Fatal("RenderIndex with limit 1 lost the first module")
	}
}
