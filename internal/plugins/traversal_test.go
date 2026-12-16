package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

// The install name comes from the plugin.json being installed, so a crafted
// plugin must not be able to write its plugin.json outside the plugins dir.
func TestInstallRejectsTraversalName(t *testing.T) {
	root := t.TempDir()
	pm := NewPluginManager(filepath.Join(root, "plugins"))
	if err := pm.Install("../escape", Plugin{Name: "../escape"}); err == nil {
		t.Fatal("Install with a traversal name succeeded")
	}
	if _, err := os.Stat(filepath.Join(root, "escape")); !os.IsNotExist(err) {
		t.Fatalf("Install wrote outside the plugins directory (stat err = %v)", err)
	}
}

// Uninstall is RemoveAll on the joined path: "" or "." would delete the
// whole plugins directory, ".." its parent, "../victim" a sibling tree.
func TestUninstallRejectsNamesThatLeaveThePluginsDir(t *testing.T) {
	root := t.TempDir()
	pluginsDir := filepath.Join(root, "plugins")
	victim := filepath.Join(root, "victim")
	if err := os.MkdirAll(victim, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(victim, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	pm := NewPluginManager(pluginsDir)
	if err := pm.Install("demo", Plugin{Name: "demo"}); err != nil {
		t.Fatalf("Install demo: %v", err)
	}
	for _, name := range []string{"", ".", "..", "../victim"} {
		if err := pm.Uninstall(name); err == nil {
			t.Errorf("Uninstall(%q) succeeded, want error", name)
		}
	}
	if _, err := os.Stat(filepath.Join(victim, "keep.txt")); err != nil {
		t.Fatalf("Uninstall deleted outside the plugins directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(pluginsDir, "demo", "plugin.json")); err != nil {
		t.Fatalf("Uninstall deleted the plugins directory itself: %v", err)
	}
}

func TestInstallUninstallOrdinaryName(t *testing.T) {
	root := t.TempDir()
	pm := NewPluginManager(filepath.Join(root, "plugins"))
	if err := pm.Install("demo", Plugin{Name: "demo", Version: "1.0.0"}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "plugins", "demo", "plugin.json")); err != nil {
		t.Fatalf("plugin.json not written: %v", err)
	}
	if err := pm.Uninstall("demo"); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "plugins", "demo")); !os.IsNotExist(err) {
		t.Fatalf("plugin directory still present (stat err = %v)", err)
	}
}
