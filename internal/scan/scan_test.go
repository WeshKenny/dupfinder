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
	groups, err := Walk(dir, false)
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

	groups, err := Walk(dir, false)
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

	groups, err := Walk(dir, false)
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
	_, err := Walk(missing, false)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

// Empty files are skipped, so two empty files are no group
func TestWalkSkipEmpty(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, dir, "a.txt", "")
	writeFile(t, dir, "b.txt", "")

	groups, err := Walk(dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if len(groups) != 0 {
		t.Errorf("expected 0 groups, got %d", len(groups))
	}
}

// A subfolder with ".git" inside is a project and gets skipped
func TestWalkSkipGitProject(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project")

	// create project/.git (MkdirAll also creates "project")
	err := os.MkdirAll(filepath.Join(project, ".git"), 0755)
	if err != nil {
		t.Fatal(err)
	}

	// duplicates inside the project (5 bytes): should be skipped
	writeFile(t, project, "a.txt", "hello")
	writeFile(t, project, "b.txt", "hello")

	// duplicates outside the project (3 bytes): should still be found
	writeFile(t, dir, "c.txt", "bye")
	writeFile(t, dir, "d.txt", "bye")

	groups, err := Walk(dir, false)
	if err != nil {
		t.Fatal(err)
	}

	// only the group outside the project
	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}
	if len(groups[3]) != 2 {
		t.Errorf("expected 2 files outside the project, got %d", len(groups[3]))
	}
}

// With includeProjects = true, the project is scanned too
func TestWalkIncludeProjects(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project")

	// create project/.git (MkdirAll also creates "project")
	err := os.MkdirAll(filepath.Join(project, ".git"), 0755)
	if err != nil {
		t.Fatal(err)
	}

	// same files as in TestWalkSkipGitProject
	writeFile(t, project, "a.txt", "hello")
	writeFile(t, project, "b.txt", "hello")
	writeFile(t, dir, "c.txt", "bye")
	writeFile(t, dir, "d.txt", "bye")

	groups, err := Walk(dir, true)
	if err != nil {
		t.Fatal(err)
	}

	// both groups: inside and outside the project
	if len(groups) != 2 {
		t.Errorf("expected 2 groups, got %d", len(groups))
	}
	if len(groups[5]) != 2 {
		t.Errorf("expected 2 files inside the project, got %d", len(groups[5]))
	}
}

// A subfolder called "node_modules" gets skipped
func TestWalkSkipNodeModules(t *testing.T) {
	dir := t.TempDir()
	modules := filepath.Join(dir, "node_modules")

	err := os.Mkdir(modules, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// duplicates inside node_modules (5 bytes): should be skipped
	writeFile(t, modules, "a.txt", "hello")
	writeFile(t, modules, "b.txt", "hello")

	// duplicates outside (3 bytes): should still be found
	writeFile(t, dir, "c.txt", "bye")
	writeFile(t, dir, "d.txt", "bye")

	groups, err := Walk(dir, false)
	if err != nil {
		t.Fatal(err)
	}

	// only the group outside node_modules
	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}
	if len(groups[3]) != 2 {
		t.Errorf("expected 2 files outside node_modules, got %d", len(groups[3]))
	}
}

// IsProject finds a git project, but not a normal folder
func TestIsProject(t *testing.T) {
	normal := t.TempDir()
	if IsProject(normal) {
		t.Errorf("normal folder should not be a project")
	}

	project := t.TempDir()
	err := os.Mkdir(filepath.Join(project, ".git"), 0755)
	if err != nil {
		t.Fatal(err)
	}
	if !IsProject(project) {
		t.Errorf("folder with .git should be a project")
	}
}

// Checking if .git folder is getting skiped
func TestWalkAlwaysSkipGitFolder(t *testing.T) {

	// create folder
	dir := t.TempDir()
	gitfolder := filepath.Join(dir, ".git")

	//create the .git folder
	err := os.Mkdir(gitfolder, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// create files in folder
	writeFile(t, gitfolder, "a.txt", "hello")
	writeFile(t, gitfolder, "b.txt", "hello")

	groups, err := Walk(dir, true)
	if err != nil {
		t.Fatal(err)
	}

	// no files should be found
	if len(groups) != 0 {
		t.Errorf("expected 0 files got %v", len(groups))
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
