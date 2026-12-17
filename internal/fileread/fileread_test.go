package fileread

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, size int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "f.bin")
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadWithinCap(t *testing.T) {
	for _, size := range []int{0, 1, 100, 1024} {
		data, err := Read(write(t, size), 1024)
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if len(data) != size {
			t.Fatalf("size %d: got %d bytes", size, len(data))
		}
	}
}

func TestReadExactCapSucceeds(t *testing.T) {
	data, err := Read(write(t, 4096), 4096)
	if err != nil || len(data) != 4096 {
		t.Fatalf("exact cap: len=%d err=%v", len(data), err)
	}
}

func TestReadOverCapFails(t *testing.T) {
	for _, size := range []int{1025, 1 << 20} {
		data, err := Read(write(t, size), 1024)
		if !errors.Is(err, ErrTooLarge) {
			t.Fatalf("size %d: err=%v, want ErrTooLarge", size, err)
		}
		if data != nil {
			t.Fatalf("size %d: data returned alongside error", size)
		}
	}
}

func TestReadMissingPreservesNotExist(t *testing.T) {
	_, err := Read(filepath.Join(t.TempDir(), "nope.json"), ConfigMax)
	if !errors.Is(err, fs.ErrNotExist) || !os.IsNotExist(err) {
		t.Fatalf("missing file err=%v, want not-exist seam preserved", err)
	}
}

func TestReadInvalidLimit(t *testing.T) {
	for _, max := range []int64{0, -1} {
		if _, err := Read(write(t, 1), max); err == nil {
			t.Fatalf("max %d: want error", max)
		}
	}
}

func TestCapsOrdered(t *testing.T) {
	if ConfigMax <= 0 || ContentMax <= ConfigMax {
		t.Fatalf("caps out of order: config=%d content=%d", ConfigMax, ContentMax)
	}
}
