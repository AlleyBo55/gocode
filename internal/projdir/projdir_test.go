package projdir

import (
	"path/filepath"
	"testing"
)

func TestDirAndPath(t *testing.T) {
	if Dir != ".gocode" {
		t.Fatalf("Dir = %q, want .gocode", Dir)
	}
	if got := Path(); got != ".gocode" {
		t.Errorf("Path() = %q, want .gocode", got)
	}
	if got, want := Path("mcp.json"), filepath.Join(".gocode", "mcp.json"); got != want {
		t.Errorf("Path(mcp.json) = %q, want %q", got, want)
	}
	if got, want := In("/home/u", "commands"), filepath.Join("/home/u", ".gocode", "commands"); got != want {
		t.Errorf("In(/home/u, commands) = %q, want %q", got, want)
	}
	if got, want := In("/work"), filepath.Join("/work", ".gocode"); got != want {
		t.Errorf("In(/work) = %q, want %q", got, want)
	}
}

func TestWellKnownPaths(t *testing.T) {
	cases := map[string]string{
		Plugins():          filepath.Join(".gocode", "plugins"),
		Skills():           filepath.Join(".gocode", "skills"),
		Commands():         filepath.Join(".gocode", "commands"),
		Memory():           filepath.Join(".gocode", "memory"),
		TeamMemory():       filepath.Join(".gocode", "team-memory"),
		MCPConfig():        filepath.Join(".gocode", "mcp.json"),
		HooksConfig():      filepath.Join(".gocode", "hooks.json"),
		AuthKeys():         filepath.Join(".gocode", "auth_keys.json"),
		TrustedTools():     filepath.Join(".gocode", "trusted_tools.json"),
		Capabilities():     filepath.Join(".gocode", "capabilities.json"),
		MemoryJSON():       filepath.Join(".gocode", "memory.json"),
		TasksJSON():        filepath.Join(".gocode", "tasks.json"),
		Profile():          filepath.Join(".gocode", "profile.json"),
		Theme():            filepath.Join(".gocode", "theme.json"),
		Keybinds():         filepath.Join(".gocode", "keybinds.json"),
		DreamLock():        filepath.Join(".gocode", "dream.lock"),
		UserCommands("/h"): filepath.Join("/h", ".gocode", "commands"),
		UserMemory("/h"):   filepath.Join("/h", ".gocode", "memory"),
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestInitDirs(t *testing.T) {
	got := InitDirs()
	want := []string{".gocode", filepath.Join(".gocode", "skills"), filepath.Join(".gocode", "plugins")}
	if len(got) != len(want) {
		t.Fatalf("InitDirs() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("InitDirs()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
