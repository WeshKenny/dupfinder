// Package cleanup decides which copy of a duplicate group to keep.
package cleanup

import (
	"fmt"
	"os"
	"path/filepath"
)

// OldestFile returns the path of the oldest file in paths.
func OldestFile(paths []string) (string, error) {

	// start with the first file as the oldest so far
	oldestPath := paths[0]
	info, err := os.Stat(oldestPath)
	if err != nil {
		return "", err
	}
	oldestTime := info.ModTime()

	// compare every file with the oldest so far
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		fileTime := info.ModTime()

		// this file is older: remember its path and its time
		if fileTime.Before(oldestTime) {
			oldestPath = path
			oldestTime = fileTime
		}
	}

	return oldestPath, nil
}

// NewestFile returns the path of the newest file in paths.
// Same as OldestFile, only the comparison is turned around.
func NewestFile(paths []string) (string, error) {

	// start with the first file as the newest so far
	newestPath := paths[0]
	info, err := os.Stat(newestPath)
	if err != nil {
		return "", err
	}
	newestTime := info.ModTime()

	// compare every file with the newest so far
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		fileTime := info.ModTime()

		// the newest so far is older than this file: remember this file
		if newestTime.Before(fileTime) {
			newestPath = path
			newestTime = fileTime
		}
	}

	return newestPath, nil
}

// ExtraFiles return all paths except kept files
func ExtraFiles(paths []string, keep string) []string {

	extrafiles := []string{}

	for _, path := range paths {
		if path != keep {
			extrafiles = append(extrafiles, path)
		}
	}
	return extrafiles
}

// TrashDir returns the trash folder inside dir.
func TrashDir(dir string) string {
	return filepath.Join(dir, "dupfinder-trash")
}

// MoveFiles moves the files into the trash folder inside dir.
// Subfolders are kept: dir\sub\a.txt goes to dir\dupfinder-trash\sub\a.txt
func MoveFiles(paths []string, dir string) error {
	trashDir := TrashDir(dir)

	for _, file := range paths {
		// part after dir, e.g. "sub\a.txt"
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		newPath := filepath.Join(trashDir, rel)

		// never overwrite a file that is already in the trash
		if _, err := os.Stat(newPath); err == nil {
			return fmt.Errorf("already in trash: %s", newPath)
		}

		// create the folder for the new place (Rename can't do that)
		err = os.MkdirAll(filepath.Dir(newPath), 0755)
		if err != nil {
			return err
		}

		err = os.Rename(file, newPath)
		if err != nil {
			return err
		}
	}
	return nil
}
