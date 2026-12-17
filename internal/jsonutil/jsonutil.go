// Package jsonutil holds the one definition of how gocode pretty-prints
// JSON for humans and for the state files it writes back to disk.
package jsonutil

import "encoding/json"

// MarshalIndent renders v as indented JSON: no prefix, two-space indent.
//
// Every state save and human-facing dump in the tree spelled that call out
// by hand - json.MarshalIndent(v, "", "  ") at 21 sites - and the copies
// had already drifted: the notebook serializer indented with a single
// space, so .ipynb files gocode wrote were formatted unlike every other
// JSON file it writes. Defining the format once means a state file, a
// session export and a notebook all come out the same way, and changing
// the format is a one-line change instead of a tree-wide sweep.
//
// Compact wire JSON (provider requests, tool results) is a different
// family and stays on json.Marshal at its call sites.
func MarshalIndent(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
