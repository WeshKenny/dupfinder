package hasher

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"

	"github.com/WeshKenny/dupfinder/internal/cleanup"
)

type Group struct {
	Size  int64
	Paths []string
	Keep  string
}

func HashGroups(groups map[int64][]string) (map[string]Group, error) {

	// create new map that stores the hash with list of files
	hashgroup := make(map[string][]string)

	// create new map that stores the size of a file
	hashsize := make(map[string]int64)

	// iterate over map
	for size, paths := range groups {

		// for eacht key-value in map iterate over files in paths
		for _, path := range paths {

			// send each file to HashFile which returns hash as string
			hash, err := HashFile(path)
			if err != nil {
				return nil, err
			}

			// add hash and files to new created map
			hashgroup[hash] = append(hashgroup[hash], path)

			// add size of file to hash
			hashsize[hash] = size
		}
	}

	// check if there are more files with same hash and only keep them
	dupes := make(map[string]Group)
	for hash, paths := range hashgroup {
		if len(paths) > 1 {
			keep, err := cleanup.OldestFile(paths)
			if err != nil {
				return nil, err
			}
			dupes[hash] = Group{Size: hashsize[hash], Paths: paths, Keep: keep}
		}
	}

	// return the map that contains files with same hash
	return dupes, nil
}

// get the hash of the given File
func HashFile(path string) (string, error) {

	// open file that got passed in the func
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}

	// closing the file at the end of the run
	defer file.Close()

	// create new hasher
	hash := sha256.New()

	// passing the file that gets passed in to the func to the hash method
	_, err = io.Copy(hash, file)
	if err != nil {
		return "", err
	}

	// convert the output from hash.Sum (bytes) to hexadecimal string
	filehash := hex.EncodeToString(hash.Sum(nil))
	return filehash, nil
}
