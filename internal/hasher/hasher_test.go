package hasher

import (
	"os"
	"path/filepath"
	"testing"
)

// Test func to check if the files have the same hash
func TestSameHash(t *testing.T) {

	// create temdir
	dir := t.TempDir()

	// create file in tempdir
	writeFile(t, dir, "a.txt", "hello")
	writeFile(t, dir, "b.txt", "hello")

	// get hash from file a.txt by passing it to the hasher.go
	hash1, err := HashFile(filepath.Join(dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}

	// get hash from file b.txt by passing it to the hasher.go
	hash2, err := HashFile(filepath.Join(dir, "b.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if hash1 != hash2 {
		t.Fatal("expected same hash, got different hashes")
	}
}

func TestNotSameHash(t *testing.T) {

	// create temdir
	dir := t.TempDir()

	// create file in tempdir
	writeFile(t, dir, "a.txt", "hello")
	writeFile(t, dir, "b.txt", "bye")

	// get hash from file a.txt by passing it to the hasher.go
	hash1, err := HashFile(filepath.Join(dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}

	// get hash from file b.txt by passing it to the hasher.go
	hash2, err := HashFile(filepath.Join(dir, "b.txt"))
	if err != nil {
		t.Fatal(err)
	}

	// check if hash is the same (should not be the same)
	if hash1 == hash2 {
		t.Fatal("expected different hashes, got same hashes")
	}
}

func TestHasherNoFile(t *testing.T) {

	// create temp dir
	dir := t.TempDir()

	// let hasher.go hash the file tempdir/does-not-exist
	_, err := HashFile(filepath.Join(dir, "does-not-exist"))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

// Test func to check if HashGroup only keeps files with the same content
func TestHashGroup(t *testing.T) {

	// create temp dir
	dir := t.TempDir()

	// all 3 files have the same size (5 bytes), but c.txt has other content
	writeFile(t, dir, "a.txt", "hello")
	writeFile(t, dir, "b.txt", "hello")
	writeFile(t, dir, "c.txt", "world")

	// build paths (just text)
	pathA := filepath.Join(dir, "a.txt")
	pathB := filepath.Join(dir, "b.txt")
	pathC := filepath.Join(dir, "c.txt")

	// build groups by hand, like scan.Walk would return it (size -> paths)
	groups := map[int64][]string{
		5: {pathA, pathB, pathC},
	}

	// hash all files and group them by hash
	dupes, err := HashGroups(groups)
	if err != nil {
		t.Fatal(err)
	}

	// only a.txt and b.txt are the same, so there should be 1 group
	if len(dupes) != 1 {
		t.Fatalf("expected 1 group, got %d", len(dupes))
	}

	// the group is stored under the hash of "hello"
	helloHash := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

	// get the group (a Group struct) for this hash
	group := dupes[helloHash]

	// this group should have 2 files (a.txt and b.txt, not c.txt)
	if len(group.Paths) != 2 {
		t.Errorf("expected 2 files, got %d", len(group.Paths))
	}

	// "hello" is 5 bytes, so the size should be 5
	if group.Size != 5 {
		t.Errorf("expected size 5, got %d", group.Size)
	}
}

// writeFile creates a file in dir with the given content.
func writeFile(t *testing.T, dir string, name string, content string) {
	t.Helper() // errors point to the calling test, not here

	// build path (just text, file does not exist yet)
	path := filepath.Join(dir, name)

	// create file and write content
	err := os.WriteFile(path, []byte(content), 0666)
	if err != nil {
		t.Fatal(err)
	}
}
