// Package projdir is the one definition of gocode's per-project state
// directory (.gocode) and every well-known path inside it. Before this
// package each caller spelled filepath.Join(".gocode", ...) out for
// itself — the plugins directory six times in cmd alone, the MCP config
// and auth-keys paths three times each, the memory store default in
// three places — so renaming the directory or a state file meant
// hunting down every copy, and a missed copy would have silently split
// state between two locations.
package projdir

import "path/filepath"

// Dir is the per-project state directory, relative to the working
// directory unless joined onto a base with In.
const Dir = ".gocode"

// Path joins elem onto Dir: Path("mcp.json") is ".gocode/mcp.json".
// Path() with no elements is Dir itself.
func Path(elem ...string) string {
	return filepath.Join(append([]string{Dir}, elem...)...)
}

// In joins Dir and elem onto base, for the user-level (~/.gocode/...)
// and explicit-working-directory variants.
func In(base string, elem ...string) string {
	return filepath.Join(append([]string{base, Dir}, elem...)...)
}

// Well-known directories inside Dir.
func Plugins() string    { return Path("plugins") }
func Skills() string     { return Path("skills") }
func Commands() string   { return Path("commands") }
func Memory() string     { return Path("memory") }
func TeamMemory() string { return Path("team-memory") }

// User-level variants, rooted at the home directory.
func UserCommands(home string) string { return In(home, "commands") }
func UserMemory(home string) string   { return In(home, "memory") }

// Well-known files inside Dir.
func MCPConfig() string    { return Path("mcp.json") }
func HooksConfig() string  { return Path("hooks.json") }
func AuthKeys() string     { return Path("auth_keys.json") }
func TrustedTools() string { return Path("trusted_tools.json") }
func Capabilities() string { return Path("capabilities.json") }
func MemoryJSON() string   { return Path("memory.json") }
func TasksJSON() string    { return Path("tasks.json") }
func Profile() string      { return Path("profile.json") }
func Theme() string        { return Path("theme.json") }
func Keybinds() string     { return Path("keybinds.json") }
func DreamLock() string    { return Path("dream.lock") }

// InitDirs are the directories project initialisation creates, in order.
func InitDirs() []string {
	return []string{Dir, Skills(), Plugins()}
}
