package scan

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestWalk(t *testing.T) {
	// create temp dir (gets deleted after the test)
	dir := t.TempDir()

	// a.txt and b.txt have the same size, c.txt is different
	writeFile(t, dir, "a.txt", "hello")
	writeFile(t, dir, "b.txt", "hello")
	writeFile(t, dir, "c.txt", "bye")

	// open func Walk from scan.go
	groups, err := Walk(dir)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(groups) // TODO: check the result instead of printing it
}

// writeFile creates a file in dir with the given content.
// t is passed in so we can call t.Fatal on errors.
func writeFile(t *testing.T, dir string, name string, content string) {
	t.Helper() // errors point to the line in TestWalk, not here

	// build path (just text, file does not exist yet)
	path := filepath.Join(dir, name)

	// create file and write content
	err := os.WriteFile(path, []byte(content), 0666)
	if err != nil {
		t.Fatal(err)
	}
}
