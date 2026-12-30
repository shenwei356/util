package pathutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestIsEmpty(t *testing.T) {
	dir := t.TempDir()
	if empty, err := IsEmpty(dir); !empty || err != nil {
		t.Fatalf("empty dir: %t, %v", empty, err)
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if empty, err := IsEmpty(dir); empty || err != nil {
		t.Fatalf("nonempty dir: %t, %v", empty, err)
	}
	if empty, err := IsEmpty(file); !empty || err != nil {
		t.Fatalf("empty file: %t, %v", empty, err)
	}
	if empty, err := IsEmpty(file + ".missing"); empty || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: %t, %v", empty, err)
	}
}

func TestPathReplacementIsLiteral(t *testing.T) {
	if got := RemoveInvalidPathChars("a:b/c", "$1"); got != "a$1b$1c" {
		t.Errorf("path = %q", got)
	}
}
