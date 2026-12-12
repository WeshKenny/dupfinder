package hasher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasher(t *testing.T) {

	// create temdir
	dir := t.TempDir()

	// create file in tempdir
	writeFile(t, dir, "a.txt", "hello")
	writeFile(t, dir, "b.txt", "hello")

	// call HashFile and show the result (only visible with -v)
	hash, err := HashFile(filepath.Join(dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Log(hash)
}

// writeFile creates a file in dir with the given content.
func writeFile(t *testing.T, dir string, name string, content string) {
	t.Helper() // errors point to the line in TestHaster, not here

	// build path (just text, file does not exist yet)
	path := filepath.Join(dir, name)

	// create file and write content
	err := os.WriteFile(path, []byte(content), 0666)
	if err != nil {
		t.Fatal(err)
	}
}
