// Package fileread is the one bounded whole-file read for the codebase.
//
// Every config, state and content load used to call os.ReadFile directly,
// so a corrupt, truncated-then-padded or simply enormous file (a session
// export, a memory store, a GOCODE.md, a notebook) was pulled into memory
// in full before any parser got a chance to reject it. Read caps that:
// it reads at most max+1 bytes and fails with ErrTooLarge past the cap,
// so memory use is bounded by the caller's budget, not by the file.
//
// Open errors are returned exactly as os.Open returns them, so existing
// os.IsNotExist / errors.Is(err, fs.ErrNotExist) checks at call sites
// keep working unchanged.
package fileread

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// ConfigMax bounds config and JSON state files: settings, hook and MCP
// config, task/memory/goal stores, plugin and profile manifests, skill
// and command definitions, project instruction files. 10 MiB is orders
// of magnitude past any legitimate file of those kinds.
const ConfigMax int64 = 10 << 20

// ContentMax bounds user content read whole: session files and imports,
// notebooks, images, and files the tools read or edit. 64 MiB keeps
// legitimate large content working while still bounding memory.
const ContentMax int64 = 64 << 20

// ErrTooLarge is returned when a file is larger than the caller's cap.
var ErrTooLarge = errors.New("file too large")

// Read reads path whole, refusing files larger than max bytes. A file of
// exactly max bytes succeeds. The cap is enforced while reading (at most
// max+1 bytes are ever held), so a file that grows between a stat and the
// read cannot slip past it.
func Read(path string, max int64) ([]byte, error) {
	if max <= 0 {
		return nil, fmt.Errorf("fileread: invalid limit %d for %s", max, path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrTooLarge, path, max)
	}
	return data, nil
}
