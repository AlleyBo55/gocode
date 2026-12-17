// Package jsonload is the one place that reads a JSON file from disk and
// unmarshals it into a value.
//
// Every store and config loader used to hand-roll the same
// os.ReadFile + os.IsNotExist + json.Unmarshal sequence and the copies had
// drifted: a missing file was an empty store in one loader, built-in
// defaults in another, a sentinel error in a third and silently swallowed
// in a fourth; a corrupt file was an error almost everywhere but "start
// fresh" for the goal tracker; and an empty (zero-byte) file — what a
// crash mid-write or a stray `touch .gocode/memory.json` leaves behind —
// was a hard "unexpected end of JSON input" error in every loader that
// treated a missing file as fine, so one empty state file bricked its
// store until the user deleted it by hand. A file saved by a Windows
// editor with a UTF-8 BOM failed the same way in every loader.
//
// Load and LoadRequired apply one rule everywhere and leave the policy to
// the caller: Load reports a missing or empty/whitespace-only file as
// found=false with a nil error (the value is left untouched, so callers
// can pre-fill defaults), LoadRequired reports a missing file as a read
// error and an empty file as a parse error, a UTF-8 BOM is stripped, and
// any other failure is returned as an *Error naming the stage that failed
// so each caller keeps its own "reading X" / "parsing X" wording verbatim.
// Error unwraps to the underlying *os.PathError or json error, so
// errors.Is(err, os.ErrNotExist) and the error text are unchanged.
package jsonload

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
)

// Stage names which half of a load failed.
type Stage int

const (
	// StageRead means the file could not be read.
	StageRead Stage = iota
	// StageParse means the file was read but is not valid JSON for the value.
	StageParse
)

// Error is a load failure. Err is the underlying read or parse error.
type Error struct {
	Stage Stage
	Err   error
}

// Error returns the underlying error's message, unchanged.
func (e *Error) Error() string { return e.Err.Error() }

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

// StageOf reports which stage err failed at. An error that did not come
// from this package is reported as StageRead.
func StageOf(err error) Stage {
	var loadErr *Error
	if errors.As(err, &loadErr) {
		return loadErr.Stage
	}
	return StageRead
}

// utf8BOM prefixes files saved by some Windows editors; json.Unmarshal
// rejects it as an invalid character.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// Load reads path and unmarshals it into v, which must be a pointer.
//
// A missing file, or a file holding only whitespace (including a
// zero-byte file), is reported as found=false with a nil error and v is
// left untouched. Any other read failure, and any parse failure, is
// returned as an *Error; v may be partially filled after a parse failure,
// exactly as with json.Unmarshal.
func Load(path string, v interface{}) (found bool, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, &Error{Stage: StageRead, Err: err}
	}
	data = bytes.TrimPrefix(data, utf8BOM)
	if len(bytes.TrimSpace(data)) == 0 {
		return false, nil
	}
	if err := json.Unmarshal(data, v); err != nil {
		return true, &Error{Stage: StageParse, Err: err}
	}
	return true, nil
}

// LoadRequired is Load for files that must exist: a missing file is a
// StageRead error wrapping the *os.PathError os.ReadFile returned, and an
// empty or whitespace-only file is a StageParse error with the same
// message json.Unmarshal gives for empty input.
func LoadRequired(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Error{Stage: StageRead, Err: err}
	}
	data = bytes.TrimPrefix(data, utf8BOM)
	if err := json.Unmarshal(data, v); err != nil {
		return &Error{Stage: StageParse, Err: err}
	}
	return nil
}
