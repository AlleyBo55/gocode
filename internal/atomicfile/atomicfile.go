// Package atomicfile writes files so a crash, kill, or power loss mid-write
// can never leave a truncated file behind: the new contents go to a temp
// file in the same directory, are flushed to disk, and are then renamed over
// the target. Readers therefore only ever see the complete old file or the
// complete new one. State stores (tasks, memory, trusted patterns, auth
// keys, ...) persist JSON that their loaders reject when it is half-written,
// so they all write through here instead of os.WriteFile, which truncates
// the target before writing a single byte.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteFile atomically replaces the file at path with data, creating the
// parent directory if needed. perm is applied to the new file (including
// when replacing an existing one), so a 0o600 state file stays 0o600. On
// any error the previous file, if any, is left untouched and no temp file
// is left behind.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", path, err)
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("creating temp file for %s: %w", path, err)
	}
	tmpName := tmp.Name()
	// Until the rename succeeds, every exit path removes the temp file and
	// leaves the original exactly as it was.
	committed := false
	defer func() {
		if !committed {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()

	// CreateTemp makes the file 0o600; set the requested mode before any
	// data lands so a permissive mode never exposes a half-written file
	// and a restrictive one is never briefly loosened.
	if err := tmp.Chmod(perm); err != nil {
		return fmt.Errorf("setting permissions on temp file for %s: %w", path, err)
	}
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("syncing %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file for %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("renaming temp file onto %s: %w", path, err)
	}
	committed = true

	// Best effort: flush the directory entry so the rename itself survives
	// a power loss. Some platforms cannot sync a directory; the file data
	// is already durable, so a failure here is not worth failing the save.
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
