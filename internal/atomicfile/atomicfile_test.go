package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestWriteFile(t *testing.T) {
	tests := []struct {
		name string
		rel  string // path under the temp dir
		data string
		perm os.FileMode
	}{
		{"new file", "state.json", `{"a":1}`, 0o644},
		{"nested parent created", "a/b/c/state.json", `{"a":1}`, 0o644},
		{"empty contents", "empty.json", "", 0o644},
		{"restrictive perm", "keys.json", `{"k":"secret"}`, 0o600},
		{"large contents", "big.json", strings.Repeat("x", 1<<20), 0o644},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.rel)
			if err := WriteFile(path, []byte(tc.data), tc.perm); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if string(got) != tc.data {
				t.Errorf("contents = %q, want %q", got, tc.data)
			}
			if runtime.GOOS != "windows" {
				info, err := os.Stat(path)
				if err != nil {
					t.Fatalf("Stat: %v", err)
				}
				if info.Mode().Perm() != tc.perm {
					t.Errorf("perm = %o, want %o", info.Mode().Perm(), tc.perm)
				}
			}
			assertNoTempLeftovers(t, filepath.Dir(path))
		})
	}
}

func TestWriteFileReplacesExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"old":true,"padding":"xxxxxxxxxx"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Shorter replacement must not leave a tail of the old contents, and
	// the requested perm replaces the old file's mode.
	if err := WriteFile(path, []byte(`{"new":1}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"new":1}` {
		t.Errorf("contents = %q, want %q", got, `{"new":1}`)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("perm = %o, want 600", info.Mode().Perm())
		}
	}
	assertNoTempLeftovers(t, filepath.Dir(path))
}

func TestWriteFileFailureLeavesOriginalAndNoTemp(t *testing.T) {
	dir := t.TempDir()
	// The target is an existing directory, so the rename cannot succeed.
	// The write must fail without disturbing anything or leaving a temp.
	target := filepath.Join(dir, "state.json")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(target, []byte(`{"a":1}`), 0o644); err == nil {
		t.Fatal("WriteFile onto a directory: got nil error, want failure")
	}
	if info, err := os.Stat(target); err != nil || !info.IsDir() {
		t.Errorf("target after failed write: info=%v err=%v, want intact directory", info, err)
	}
	assertNoTempLeftovers(t, dir)
}

func TestWriteFileConcurrentWriters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := WriteFile(path, []byte(`{"writer":-1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			payload := []byte(fmt.Sprintf(`{"writer":%d,"pad":%q}`, i, strings.Repeat("y", 4096)))
			if err := WriteFile(path, payload, 0o644); err != nil {
				t.Errorf("writer %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Whatever won, the file is one writer's complete payload, never a mix.
	if !strings.HasPrefix(string(got), `{"writer":`) || !strings.HasSuffix(string(got), `"}`) {
		t.Errorf("final contents look torn: %.40q...%q", got, got[len(got)-10:])
	}
	assertNoTempLeftovers(t, filepath.Dir(path))
}

func assertNoTempLeftovers(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temp file left behind: %s", filepath.Join(dir, e.Name()))
		}
	}
}
