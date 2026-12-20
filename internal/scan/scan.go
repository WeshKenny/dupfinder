// Package scan walks through a folder and groups the files by size.
package scan

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Walk returns all files in dir grouped by size (only groups with 2+ files).
// Empty files and project folders (see IsProject) are skipped if flag --include-project isn't set
func Walk(dir string, includeProjects bool) (map[int64][]string, error) {
	// size -> list of paths (inside Walk, so each call starts empty)
	var filesize = make(map[int64][]string)

	// step 1: go through dir and all subfolders, collect files by size
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		// entry could not be read: pass the error up to Walk
		if err != nil {
			return err
		}

		if d.IsDir() {

			// .git folder: always skip
			if d.Name() == ".git" {
				return filepath.SkipDir
			}

			// project folder: skip it with everything inside
			if !includeProjects && IsProject(path) {
				return filepath.SkipDir
			}
			// normal folder: WalkDir goes into it
			return nil
		}

		// get file info (Info() takes nothing, but returns two values)
		info, err := d.Info()
		if err != nil {
			return err
		}

		// skip empty files: all empty files look the same, but are no real duplicates
		if info.Size() == 0 {
			return nil
		}

		// add path to the list for this size
		// if the size is new, the list is just empty
		filesize[info.Size()] = append(filesize[info.Size()], path)

		return nil // all good, go to the next entry
	})
	// error from WalkDir: no map (nil), only pass the error to main.go
	if err != nil {
		return nil, err
	}

	// step 2: only keep groups with more than one file
	var dupes = make(map[int64][]string)
	for size, paths := range filesize { // size = key, paths = list
		if len(paths) > 1 { // len = number of items in the list
			dupes[size] = paths // put the whole list under this size
		}
	}
	return dupes, nil // all good: return map, no error
}

// IsProject reports whether dir is a project folder.
// Files in there are needed, even if they are duplicates.
func IsProject(dir string) bool {
	// node_modules: can be seen by the name
	if filepath.Base(dir) == "node_modules" {
		return true
	}

	// git project: has a ".git" inside
	// filepath.Join only builds the path, os.Stat checks if it really exists
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}
