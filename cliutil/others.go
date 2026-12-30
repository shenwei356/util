package cliutil

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shenwei356/util/exec"
	"github.com/shenwei356/xopen"
)

// ReadKVs reads key/value pairs from the first two tab-delimited columns.
func ReadKVs(file string, ignoreCase bool) (kvs map[string]string, err error) {
	kvs = make(map[string]string)
	var reader *xopen.Reader
	if isStdin(file) {
		// Hide Close so the decoder leaves the caller's stdin open.
		reader, err = xopen.Buf(struct{ io.Reader }{os.Stdin})
	} else if command, ok := strings.CutPrefix(file, "|"); ok {
		cmd, commandErr := exec.Command(command)
		if commandErr != nil {
			return kvs, commandErr
		}
		pipe, pipeErr := cmd.StdoutPipe()
		if pipeErr != nil {
			return kvs, pipeErr
		}
		if err = cmd.Start(); err != nil {
			return kvs, err
		}
		defer func() {
			_ = pipe.Close()
			if err != nil {
				_ = cmd.Process.Kill()
			}
			waitErr := cmd.Wait()
			if err == nil {
				err = waitErr
			}
		}()
		reader, err = xopen.Buf(struct{ io.Reader }{pipe})
	} else {
		reader, err = xopen.Ropen(file)
	}
	if err == xopen.ErrNoContent {
		return kvs, nil
	}
	if err != nil {
		return kvs, err
	}
	defer func() {
		if closeErr := reader.Close(); err == nil {
			err = closeErr
		}
	}()

	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return kvs, readErr
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if key, rest, ok := strings.Cut(line, "\t"); ok {
			value, _, _ := strings.Cut(rest, "\t")
			if ignoreCase {
				key = strings.ToLower(key)
			}
			kvs[key] = value
		}
		if readErr == io.EOF {
			return kvs, nil
		}
	}
}

// DropCR removes last "\r" if it is.
func DropCR(data []byte) []byte {
	if len(data) > 0 && data[len(data)-1] == '\r' {
		return data[0 : len(data)-1]
	}
	return data
}

// DropLF removes "\n"
func DropLF(data []byte) []byte {
	if len(data) > 0 && data[len(data)-1] == '\n' {
		return data[0 : len(data)-1]
	}
	return data
}

func GetFileList(args []string, checkFile bool) []string {
	files := make([]string, 0, 1000)
	if len(args) == 0 {
		files = append(files, "-")
	} else {
		for _, file := range args {
			if isStdin(file) {
				continue
			}
			if !checkFile {
				continue
			}
			if _, err := os.Stat(file); err != nil {
				CheckError(fmt.Errorf("%s: %w", file, err))
			}
		}
		files = args
	}
	return files
}

func GetFileListFromFile(file string, checkFile bool) ([]string, error) {
	fh, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("read file list from '%s': %w", file, err)
	}

	defer fh.Close()

	lists := make([]string, 0, 1000)
	scanner := bufio.NewScanner(fh)
	for scanner.Scan() {
		_file := scanner.Text()
		if strings.TrimSpace(_file) == "" {
			continue
		}
		if checkFile && !isStdin(_file) {
			if _, err = os.Stat(_file); err != nil {
				return lists, fmt.Errorf("check file '%s': %w", _file, err)
			}
		}
		lists = append(lists, _file)
	}
	if err = scanner.Err(); err != nil {
		return nil, fmt.Errorf("read file list from '%s': %w", file, err)
	}

	return lists, nil
}
