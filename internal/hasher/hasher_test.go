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
