package cliutil

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
	gzip "github.com/klauspost/pgzip"
	"github.com/shenwei356/xopen"
	"github.com/ulikunitz/xz"
)

func TestReadKVsPropagatesGzipError(t *testing.T) {
	for _, input := range []string{"", "key\tvalue\n"} {
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		if _, err := w.Write([]byte(input)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "data")
		if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := ReadKVs(path, false)
		if err != nil || (input == "" && len(got) != 0) || (input != "" && got["key"] != "value") {
			t.Fatalf("valid gzip %q: records = %v, error = %v", input, got, err)
		}
		data := buf.Bytes()
		data[len(data)-8] ^= 1 // Corrupt the checksum while preserving the records.
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadKVs(path, false); !errors.Is(err, gzip.ErrChecksum) {
			t.Fatalf("corrupt gzip %q: error = %v, want %v", input, err, gzip.ErrChecksum)
		}
	}
}

func TestGetFileListFromFileRejectsStatErrors(t *testing.T) {
	dir := t.TempDir()
	loop := filepath.Join(dir, "loop")
	if err := os.Symlink("loop", loop); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	file := filepath.Join(dir, "list")
	if err := os.WriteFile(file, []byte("-\n"+loop+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := GetFileListFromFile(file, true); err == nil || len(got) != 1 || got[0] != "-" {
		t.Fatalf("files = %q, error = %v", got, err)
	}
}

func TestGetFileListFromFileClosesFile(t *testing.T) {
	if _, err := os.ReadDir("/proc/self/fd"); err != nil {
		t.Skip("requires /proc/self/fd")
	}
	old := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(old)
	file := filepath.Join(t.TempDir(), "list")
	if err := os.WriteFile(file, []byte("-\n"), 0600); err != nil {
		t.Fatal(err)
	}
	files, err := GetFileListFromFile(file, true)
	if err != nil || len(files) != 1 || files[0] != "-" {
		t.Fatalf("files = %q, error = %v", files, err)
	}
	handles, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	for _, handle := range handles {
		if target, _ := os.Readlink(filepath.Join("/proc/self/fd", handle.Name())); target == file {
			t.Fatal("file list descriptor is still open")
		}
	}
}

func TestReadKVsPreservesTextAndOtherCompressionFormats(t *testing.T) {
	long := strings.Repeat("x", 70<<10)
	input := "\uFEFFKey\tfirst\r\nLast\t" + long + "\tignored"
	for _, format := range []string{"plain", "xz", "zstd"} {
		t.Run(format, func(t *testing.T) {
			var buf bytes.Buffer
			var w io.WriteCloser
			var err error
			switch format {
			case "plain":
				buf.WriteString(input)
			case "xz":
				w, err = xz.NewWriter(&buf)
			case "zstd":
				w, err = zstd.NewWriter(&buf)
			}
			if err != nil {
				t.Fatal(err)
			}
			if w != nil {
				if _, err := io.WriteString(w, input); err != nil {
					t.Fatal(err)
				}
				if err := w.Close(); err != nil {
					t.Fatal(err)
				}
			}
			file := filepath.Join(t.TempDir(), "pairs")
			if err := os.WriteFile(file, buf.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := ReadKVs(file, true)
			if err != nil || len(got) != 2 || got["key"] != "first" || got["last"] != long {
				t.Fatalf("keys or values changed, error: %v", err)
			}
		})
	}
}

func TestReadKVsBzip2AndLZ4(t *testing.T) {
	for _, ext := range []string{".bz2", ".lz4"} {
		t.Run(ext, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "pairs"+ext)
			w, err := xopen.Wopen(file)
			if err != nil {
				t.Fatal(err)
			}
			_, writeErr := io.WriteString(w, "k\tv\n")
			if err := errors.Join(writeErr, w.Close()); err != nil {
				t.Fatal(err)
			}
			got, err := ReadKVs(file, false)
			if err != nil || len(got) != 1 || got["k"] != "v" {
				t.Fatalf("ReadKVs = %q, %v", got, err)
			}
		})
	}
}

func TestReadKVsCommand(t *testing.T) {
	if os.Getenv("UTIL_KV_TEST_COMMAND") != "" {
		switch arg := os.Args[len(os.Args)-1]; arg {
		case "empty":
			os.Exit(0)
		case "fail":
			os.Exit(3)
		default:
			if _, err := io.WriteString(os.Stdout, "key\t"+arg+"\n"); err != nil {
				os.Exit(4)
			}
			os.Exit(0)
		}
	}
	t.Setenv("UTIL_KV_TEST_COMMAND", "1")
	command := `|"` + os.Args[0] + `" -test.run=^TestReadKVsCommand$ -- `
	got, err := ReadKVs(command+`"a\tb"`, false)
	if err != nil || got["key"] != `a\tb` {
		t.Fatalf("command output = %q, %v", got, err)
	}
	if got, err := ReadKVs(command+"empty", false); err != nil || len(got) != 0 {
		t.Fatalf("empty command output = %q, %v", got, err)
	}
	if _, err := ReadKVs(command+"fail", false); err == nil {
		t.Fatal("nonzero command exit was discarded")
	}
}
