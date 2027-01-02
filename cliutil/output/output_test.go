package output

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

func TestReplacementIdentity(t *testing.T) {
	for _, changeTemp := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "out.csv")
		if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
		m := New()
		tmp, err := m.Prepare(path)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(tmp) != filepath.Dir(path) {
			t.Fatalf("unexpected temporary path %q", tmp)
		}
		changed := path
		if changeTemp {
			changed = tmp
		}
		if err := os.Rename(changed, changed+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(changed, []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := m.CommitFile(path); err == nil {
			t.Fatal("accepted a different file")
		}
		if got, err := os.ReadFile(changed); err != nil || string(got) != "new" {
			t.Fatalf("unrelated file changed: %q, %v", got, err)
		}
	}
}

func TestOutputReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "results.csv.gz")
	if err := os.WriteFile(path, []byte("old"), 0640); err != nil {
		t.Fatal(err)
	}
	old, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	for _, commit := range []bool{false, true} {
		tmp, err := m.Prepare(path)
		if err != nil || tmp == path || filepath.Ext(tmp) != ".gz" {
			t.Fatalf("prepare = %q, %v", tmp, err)
		}
		if err := os.WriteFile(tmp, []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := m.Prepare(path); err == nil {
			t.Fatal("duplicate output accepted")
		}
		if name, err := m.Reopen(path); err != nil || name != tmp {
			t.Fatalf("reopen = %q, %v", name, err)
		}
		assertOutput(t, path, "old")
		want := "old"
		if commit {
			if err := m.Commit(); err != nil {
				t.Fatal(err)
			}
			want = "new"
		}
		if err := m.Abort(); err != nil {
			t.Fatal(err)
		}
		assertOutput(t, path, want)
		if now, err := os.Stat(path); err != nil || now.Mode().Perm() != old.Mode().Perm() {
			t.Fatalf("permissions changed: %v, %v", now, err)
		}
		if _, err := os.Stat(tmp); !os.IsNotExist(err) {
			t.Fatalf("temporary file: %v", err)
		}
	}
}

func assertOutput(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Fatalf("%s = %q, %v; want %q", path, got, err, want)
	}
}

func TestOutputIndependentCommits(t *testing.T) {
	dir := t.TempDir()
	m := New()
	var wg sync.WaitGroup
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			tmp, err := m.Prepare(path)
			if err != nil {
				t.Error(err)
				return
			}
			if err := os.WriteFile(tmp, []byte("new"), 0600); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if err := m.CommitFile(filepath.Join(dir, "a")); err != nil {
		t.Fatal(err)
	}
	if err := m.Abort(); err != nil {
		t.Fatal(err)
	}
	assertOutput(t, filepath.Join(dir, "a"), "new")
	assertOutput(t, filepath.Join(dir, "b"), "old")
}

func TestTemporaryBase(t *testing.T) {
	for _, tc := range []struct{ base, prefix, ext string }{
		{"report.csv", ".report-", ".csv"},
		{"report.csv.gz", ".report.csv-", ".gz"},
		{"report", ".report-", ""},
		{strings.Repeat("表", 84) + ".gz", ".表", ".gz"},
	} {
		got := temporaryBase(tc.base)
		if !strings.HasPrefix(got, tc.prefix) || !strings.HasSuffix(got, tc.ext) ||
			len(got) <= len(tc.prefix)+len(tc.ext) || len(got) > 255 || !utf8.ValidString(got) {
			t.Errorf("unexpected temporary name for %q: %q", tc.base, got)
		}
	}
}

func TestOutputNewFile(t *testing.T) {
	for _, mode := range []string{"abort", "changed", "commit"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sub", "new.csv")
			var m Manager
			name, err := m.Prepare(path)
			if err != nil || name == path || filepath.Dir(name) != filepath.Dir(path) {
				t.Fatalf("prepare: %q, %v", name, err)
			}
			if err := os.WriteFile(name, []byte("complete"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("visible before commit: %v", err)
			}
			switch mode {
			case "abort":
				if err := m.Abort(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("partial file: %v", err)
				}
			case "changed":
				if err := os.WriteFile(path, []byte("other"), 0600); err != nil {
					t.Fatal(err)
				}
				if _, err := m.Reopen(path); err == nil {
					t.Fatal("accepted replacement")
				}
				if err := m.Commit(); err == nil {
					t.Fatal("ignored changed identity")
				}
				assertOutput(t, path, "other")
			case "commit":
				if err := m.Commit(); err != nil {
					t.Fatal(err)
				}
				if err := m.Abort(); err != nil {
					t.Fatal(err)
				}
				assertOutput(t, path, "complete")
			}
			if _, err := os.Stat(name); !os.IsNotExist(err) {
				t.Fatalf("temporary file left: %v", err)
			}
		})
	}
}

func TestOutputStreams(t *testing.T) {
	m := New()
	for _, path := range []string{"-", os.DevNull} {
		if got, err := m.Prepare(path); err != nil || got != path {
			t.Fatalf("stream %q: %q %v", path, got, err)
		}
	}
	if len(m.files) != 0 {
		t.Fatal("streams must not be tracked")
	}
}

// Close the writer before publishing or discarding the temporary file.
func ExampleManager() {
	outputs := New()
	defer outputs.Abort()
	name, err := outputs.Prepare("report.csv")
	if err != nil {
		panic(err)
	}
	f, err := os.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(f)
	for _, line := range []string{"id,value\n", "1,42\n", "2,17\n"} {
		if _, err := w.WriteString(line); err != nil {
			panic(errors.Join(err, f.Close()))
		}
	}
	if err := errors.Join(w.Flush(), f.Close()); err != nil {
		panic(err)
	}
	if err := outputs.Commit(); err != nil {
		panic(err)
	}
}
