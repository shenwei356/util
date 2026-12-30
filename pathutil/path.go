package pathutil

import (
	"io"
	"os"
	"regexp"
)

// Exists checks if a file or directory exists.
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// LinkExists checks if link exists.
func LinkExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// DirExists checks if a path exists and is a directory.
func DirExists(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err == nil && fi.IsDir() {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// IsEmpty checks if a given path is empty.
func IsEmpty(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if fi.IsDir() {
		f, err := os.Open(path)
		if err != nil {
			return false, err
		}
		defer f.Close()
		_, err = f.Readdirnames(1)
		if err == io.EOF {
			return true, nil
		}
		return false, err
	}
	return fi.Size() == 0, nil
}

// IsDir checks if a given path is a directory.
func IsDir(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return fi.IsDir(), nil
}

// ReInvalidPathChars is used to remove invalid path characters
var ReInvalidPathChars = regexp.MustCompile(`[<>:"/\\\|?\*]+`)

// RemoveInvalidPathChars replaces invalid path characters with literal repl.
func RemoveInvalidPathChars(s string, repl string) string {
	return ReInvalidPathChars.ReplaceAllLiteralString(s, repl)
}
