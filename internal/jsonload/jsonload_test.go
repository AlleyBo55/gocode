package jsonload

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type sample struct {
	Name string `json:"name"`
	N    int    `json:"n"`
}

func write(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	path := write(t, "ok.json", `{"name":"a","n":2}`)
	var s sample
	found, err := Load(path, &s)
	if err != nil || !found || s.Name != "a" || s.N != 2 {
		t.Fatalf("found=%v err=%v s=%+v", found, err, s)
	}
}

func TestLoadMissingLeavesValueUntouched(t *testing.T) {
	s := sample{Name: "default", N: 7}
	found, err := Load(filepath.Join(t.TempDir(), "nope.json"), &s)
	if err != nil || found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if s.Name != "default" || s.N != 7 {
		t.Fatalf("value changed: %+v", s)
	}
}

func TestLoadEmptyAndWhitespaceAreNotFound(t *testing.T) {
	for _, content := range []string{"", " \n\t", "\xef\xbb\xbf"} {
		path := write(t, "empty.json", content)
		s := sample{Name: "default"}
		found, err := Load(path, &s)
		if err != nil || found || s.Name != "default" {
			t.Fatalf("content %q: found=%v err=%v s=%+v", content, found, err, s)
		}
	}
}

func TestLoadStripsBOM(t *testing.T) {
	path := write(t, "bom.json", "\xef\xbb\xbf{\"name\":\"b\",\"n\":1}")
	var s sample
	found, err := Load(path, &s)
	if err != nil || !found || s.Name != "b" {
		t.Fatalf("found=%v err=%v s=%+v", found, err, s)
	}
}

func TestLoadNullIsFound(t *testing.T) {
	path := write(t, "null.json", "null")
	var s *sample
	found, err := Load(path, &s)
	if err != nil || !found || s != nil {
		t.Fatalf("found=%v err=%v s=%v", found, err, s)
	}
}

func TestLoadCorruptIsParseStage(t *testing.T) {
	path := write(t, "bad.json", `{"name":`)
	var s sample
	found, err := Load(path, &s)
	if err == nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if StageOf(err) != StageParse {
		t.Fatalf("stage=%v err=%v", StageOf(err), err)
	}
}

func TestLoadDirectoryIsReadStage(t *testing.T) {
	var s sample
	found, err := Load(t.TempDir(), &s)
	if err == nil || found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if StageOf(err) != StageRead {
		t.Fatalf("stage=%v err=%v", StageOf(err), err)
	}
}

func TestLoadRequiredMissingKeepsPathError(t *testing.T) {
	var s sample
	err := LoadRequired(filepath.Join(t.TempDir(), "nope.json"), &s)
	if err == nil {
		t.Fatal("expected error")
	}
	if StageOf(err) != StageRead {
		t.Fatalf("stage=%v err=%v", StageOf(err), err)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("errors.Is(os.ErrNotExist) false for %v", err)
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("errors.As(*os.PathError) false for %v", err)
	}
}

func TestLoadRequiredEmptyIsParseStage(t *testing.T) {
	path := write(t, "empty.json", "")
	var s sample
	err := LoadRequired(path, &s)
	if err == nil || StageOf(err) != StageParse {
		t.Fatalf("err=%v stage=%v", err, StageOf(err))
	}
	if err.Error() != "unexpected end of JSON input" {
		t.Fatalf("message changed: %q", err.Error())
	}
}

func TestLoadRequiredValidAndBOM(t *testing.T) {
	path := write(t, "ok.json", "\xef\xbb\xbf{\"name\":\"c\",\"n\":3}")
	var s sample
	if err := LoadRequired(path, &s); err != nil || s.Name != "c" || s.N != 3 {
		t.Fatalf("err=%v s=%+v", err, s)
	}
}
