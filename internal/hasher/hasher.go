package hasher

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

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
