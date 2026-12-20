package cleanup

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOldestFile(t *testing.T) {
	dir := t.TempDir()

	// a = 2026, b = 2020 (oldest), c = 2024
	pathA := writeFile(t, dir, "a.txt", "hello", 2026)
	pathB := writeFile(t, dir, "b.txt", "hello", 2020)
	pathC := writeFile(t, dir, "c.txt", "hello", 2024)

	// create list of the Files
	files := []string{pathA, pathB, pathC}

	// call OldestFile Func to identify the oldest file
	keepfile, err := OldestFile(files)
	if err != nil {
		t.Fatal(err)
	}
	if keepfile != pathB {
		t.Fatalf("expected file b.txt, but got %v", keepfile)
	}
}

func TestNewestFile(t *testing.T) {
	dir := t.TempDir()

	// a = 2026 (newest), b = 2020, c = 2024
	pathA := writeFile(t, dir, "a.txt", "hello", 2026)
	pathB := writeFile(t, dir, "b.txt", "hello", 2020)
	pathC := writeFile(t, dir, "c.txt", "hello", 2024)

	// create list of the files
	files := []string{pathA, pathB, pathC}

	// call NewestFile to find the newest file
	keepfile, err := NewestFile(files)
	if err != nil {
		t.Fatal(err)
	}
	if keepfile != pathA {
		t.Fatalf("expected file a.txt, but got %v", keepfile)
	}
}

func TestExtraFiles(t *testing.T) {
	paths := []string{"a.txt", "b.txt", "c.txt"}

	extra := ExtraFiles(paths, "b.txt")

	// 1. two files left?
	if len(extra) != 2 {
		t.Fatalf("expected 2 files, got %d", len(extra))
	}

	// 2. the right ones? (b.txt is kept, so it must be missing)
	if extra[0] != "a.txt" || extra[1] != "c.txt" {
		t.Errorf("expected a.txt and c.txt, got %v", extra)
	}
}

// writeFile creates a file and sets its date to the given year.
func writeFile(t *testing.T, dir, name, content string, year int) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0666); err != nil {
		t.Fatal(err)
	}
	date := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, date, date); err != nil {
		t.Fatal(err)
	}
	return path
}
