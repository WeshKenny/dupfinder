package cleanup

import (
	"os"
)

// oldestFile returns the path of the oldest file in paths.
func OldestFile(paths []string) (string, error) {

	// remember the oldest so far: start with the first file
	oldestPath := paths[0]
	info, err := os.Stat(oldestPath)
	if err != nil {
		return "", err
	}
	oldestTime := info.ModTime()

	// compare every other file with the oldest so far
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		fileTime := info.ModTime()

		if fileTime.Before(oldestTime) {
			oldestPath = path
			oldestTime = fileTime
		}
	}

	return oldestPath, nil
}
