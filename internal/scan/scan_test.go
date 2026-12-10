package scan

import (
	"os"
	"path/filepath"
	"testing"
)

// TEST 1: Testing the walk func from scan.go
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

	//check if there is only 1 group (file a.txt and b.txt)
	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	// check if there is 2 files in group 5 (bytes)
	if len(groups[5]) != 2 {
		t.Errorf("expected 2 files, got %v", len(groups[5]))
	}
}

// TEST 2: Checking if a file is getting scanned correctly in subfolder
func TestWalkSubFolder(t *testing.T) {

	//build path for the subfolder
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")

	//create the subfolder
	err := os.Mkdir(sub, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// create file in temp folder an one in sub folder
	writeFile(t, dir, "a.txt", "test")
	writeFile(t, sub, "b.txt", "test")

	groups, err := Walk(dir)
	if err != nil {
		t.Fatal(err)
	}

	//check if there is only 1 group (file a.txt and b.txt)
	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	// check if there is 2 files in group 5 (bytes)
	if len(groups[4]) != 2 {
		t.Errorf("expected 2 files, got %v", len(groups[4]))
	}
}

// Check it files are different size
func TestWalkDiffSize(t *testing.T) {

	// create temp dir (gets deleted after the test)
	dir := t.TempDir()

	// a.txt and b.txt have diffrent sizes
	writeFile(t, dir, "a.txt", "bye")
	writeFile(t, dir, "b.txt", "hello")

	groups, err := Walk(dir)
	if err != nil {
		t.Fatal(err)
	}

	// if output is bigger then 0 print Error
	if len(groups) > 0 {
		t.Errorf("expected 0 groups, got %d", len(groups))
	}
}

func TestWalkNoDirFound(t *testing.T) {

	// create temp dir
	dir := t.TempDir()

	// missing points to tempdir/does-not-exist
	missing := filepath.Join(dir, "does-not-exist")

	// let scan.go scan throu tempdir/does-not-exist
	_, err := Walk(missing)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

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
