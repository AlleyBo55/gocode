package notebook

import (
	"encoding/json"
	"strings"
	"testing"
)

// A notebook written by Jupyter: code cells carry id + execution_count,
// and nbformat allows source as a single string instead of a line array.
// Editing one cell must not strip those fields from every cell, and a
// string source must parse.
func TestNotebookRoundTripPreservesCellFields(t *testing.T) {
	data := []byte(`{
  "cells": [
    {"cell_type": "code", "execution_count": 7, "id": "abc123",
     "metadata": {}, "outputs": [], "source": ["x = 1\n"]},
    {"cell_type": "markdown", "id": "def456", "metadata": {},
     "source": "# Title\n"}
  ],
  "metadata": {"kernelspec": {"name": "python3"}},
  "nbformat": 4, "nbformat_minor": 5
}`)
	nb, err := ParseNotebookBytes(data)
	if err != nil {
		t.Fatalf("ParseNotebookBytes: %v", err)
	}
	if got := strings.Join(nb.Cells[1].Source, ""); got != "# Title\n" {
		t.Errorf("string source parsed as %q, want %q", got, "# Title\n")
	}
	out, err := nb.Serialize()
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	var round struct {
		Cells []map[string]interface{} `json:"cells"`
	}
	if err := json.Unmarshal(out, &round); err != nil {
		t.Fatalf("reparse serialized notebook: %v", err)
	}
	if round.Cells[0]["id"] != "abc123" || round.Cells[0]["execution_count"] != float64(7) {
		t.Errorf("code cell lost id/execution_count: %v", round.Cells[0])
	}
	if round.Cells[1]["id"] != "def456" {
		t.Errorf("markdown cell lost id: %v", round.Cells[1])
	}
}
