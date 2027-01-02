// Package output stages regular files beside their destinations for publication after successful writes.
package output

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"unicode/utf8"
)

// Manager tracks the outputs of one operation. Its zero value is usable.
// Prepare and Reopen may run concurrently for distinct files. Finish all writes
// and close all writers before Commit or Abort. Callers must rule out aliases
// and concurrent writers. Identity checks and renames are separate operations.
type Manager struct {
	mu    sync.Mutex
	files map[string]*outputFile
}

// New returns an independent set of outputs.
func New() *Manager { return &Manager{} }

type outputFile struct {
	target, name      string
	original, created os.FileInfo
}

// Prepare creates a temporary sibling of a regular destination, including a
// new one, and returns its name. Streams and "-" pass through. Use the same
// path for Reopen, CommitFile and AbortFile. Keep the working directory fixed.
func (m *Manager) Prepare(path string) (string, error) {
	if path == "-" {
		return path, nil
	}
	info, err := os.Stat(path)
	target := path
	perm := os.FileMode(0666) // Honor the caller's umask for a new output.
	switch {
	case os.IsNotExist(err):
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			return "", fmt.Errorf("cannot resolve output: %w", err)
		}
		// Preserve symlink/.. traversal in the actual parent path.
		if dir, _ := filepath.Split(path); dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return "", err
			}
		}
	case err != nil:
		return "", err
	case info.IsDir():
		return "", fmt.Errorf("output is a directory: %s", path)
	case !info.Mode().IsRegular():
		return path, nil
	default:
		target, err = filepath.EvalSymlinks(path)
		if err != nil {
			return "", err
		}
		// Directory write access alone must not bypass file permissions.
		probe, err := os.OpenFile(target, os.O_WRONLY, 0)
		if err != nil {
			return "", err
		}
		if err := probe.Close(); err != nil {
			return "", err
		}
		perm = 0600
	}

	// Use the requested name even when staging beside a symlink target.
	dir, _ := filepath.Split(target)
	name := dir + temporaryBase(filepath.Base(path))
	tmp, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return "", err
	}
	created, err := tmp.Stat()
	if err = errors.Join(err, tmp.Close()); err != nil {
		return "", errors.Join(err, os.Remove(name))
	}
	f := &outputFile{target: target, name: name, original: info, created: created}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.files == nil {
		m.files = make(map[string]*outputFile)
	}
	if _, ok := m.files[path]; ok {
		return "", errors.Join(fmt.Errorf("output already open: %s", path), f.discard())
	}
	m.files[path] = f
	return name, nil
}

// Keep the final extension so writers can infer compression from the path.
func temporaryBase(base string) string {
	ext := filepath.Ext(base)
	stem := base[:len(base)-len(ext)]
	if stem == "" {
		stem = "output" // A dotfile such as .gz can itself be an extension.
	}
	suffix := "-" + rand.Text()
	// Fit the common 255-byte component limit without splitting a UTF-8 rune.
	limit := 255 - len(".") - len(suffix)
	if len(ext) > limit {
		ext = ""
	}
	limit -= len(ext)
	if len(stem) > limit {
		for limit > 0 && !utf8.RuneStart(stem[limit]) {
			limit--
		}
		stem = stem[:limit]
	}
	return "." + stem + suffix + ext
}

func verifyOutput(path string, expected os.FileInfo) error {
	now, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(now, expected) {
		return fmt.Errorf("output changed during processing: %s", path)
	}
	return nil
}

func (f *outputFile) verify() error {
	if err := verifyOutput(f.name, f.created); err != nil {
		return err
	}
	if f.original != nil {
		return verifyOutput(f.target, f.original)
	}
	if _, err := os.Lstat(f.target); !os.IsNotExist(err) {
		if err != nil {
			return err
		}
		return fmt.Errorf("output appeared during processing: %s", f.target)
	}
	return nil
}

// Reopen verifies a pending file before another batch. Unmanaged paths
// pass through unchanged for callers that also stream files directly.
func (m *Manager) Reopen(path string) (string, error) {
	m.mu.Lock()
	f := m.files[path]
	m.mu.Unlock()
	if f == nil {
		return path, nil
	}
	if err := f.verify(); err != nil {
		return "", err
	}
	return f.name, nil
}

// Never remove another file that has taken the name of our output.
func (f *outputFile) discard() error {
	if err := verifyOutput(f.name, f.created); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.Remove(f.name)
}

// CommitFile publishes one completed output independently, e.g. a live report.
func (m *Manager) CommitFile(path string) error {
	return m.finishFile(path, true)
}

// AbortFile discards one unfinished output.
func (m *Manager) AbortFile(path string) error {
	return m.finishFile(path, false)
}

func (m *Manager) finishFile(path string, publish bool) error {
	m.mu.Lock()
	f := m.files[path]
	delete(m.files, path)
	m.mu.Unlock()
	if f == nil {
		return nil
	}
	if !publish {
		return f.discard()
	}
	err := f.verify()
	if err == nil && f.original != nil {
		err = os.Chmod(f.name, f.original.Mode().Perm())
	}
	if err == nil {
		err = os.Rename(f.name, f.target)
	}
	if err != nil {
		return errors.Join(err, f.discard())
	}
	return nil
}

// Commit publishes each file in path order using a same-directory rename.
// A failure discards remaining outputs but cannot undo prior renames.
func (m *Manager) Commit() error { return m.finish(true) }

// Abort removes unfinished outputs. It is safe to defer Abort before Prepare.
func (m *Manager) Abort() error { return m.finish(false) }

func (m *Manager) finish(publish bool) error {
	m.mu.Lock()
	paths := make([]string, 0, len(m.files))
	for path := range m.files {
		paths = append(paths, path)
	}
	m.mu.Unlock()
	sort.Strings(paths)
	var err error
	for _, path := range paths {
		err = errors.Join(err, m.finishFile(path, publish && err == nil))
	}
	return err
}
