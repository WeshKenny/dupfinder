// Package cleanup decides which copy of a duplicate group to keep.
package cleanup

import (
	"os"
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
