package cliutil

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/klauspost/compress/zstd"
	gzip "github.com/klauspost/pgzip"
	"github.com/shenwei356/util/exec"
	"github.com/shenwei356/xopen"
	"github.com/ulikunitz/xz"
)

// ReadKVs reads key/value pairs from the first two tab-delimited columns.
func ReadKVs(file string, ignoreCase bool) (kvs map[string]string, err error) {
	kvs = make(map[string]string)
	src, finish, err := openKVInput(file)
	if err != nil {
		return kvs, err
	}
	if finish != nil {
		defer func() {
			if closeErr := finish(); err == nil {
				err = closeErr
			}
		}()
	}

	reader, closeDecoder, err := kvReader(src)
	if err != nil {
		return kvs, err
	}
	if closeDecoder != nil {
		defer closeDecoder()
	}
	for first := true; ; first = false {
		line, readErr := reader.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return kvs, readErr
		}
		if first {
			line = strings.TrimPrefix(line, "\uFEFF")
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

func openKVInput(file string) (io.Reader, func() error, error) {
	if isStdin(file) {
		return os.Stdin, nil, nil
	}
	if command, ok := strings.CutPrefix(file, "|"); ok {
		cmd, err := exec.Command(command)
		if err != nil {
			return nil, nil, err
		}
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			return nil, nil, err
		}
		if err = cmd.Start(); err != nil {
			return nil, nil, err
		}
		return pipe, func() error {
			pipe.Close()
			return cmd.Wait()
		}, nil
	}
	src, err := xopen.XReader(file)
	if err != nil {
		return nil, nil, err
	}
	if closer, ok := src.(io.Closer); ok {
		return src, closer.Close, nil
	}
	return src, nil, nil
}

// Select the decoder before reading lines so a first-read error cannot be
// mistaken for a clean empty stream.
func kvReader(src io.Reader) (*bufio.Reader, func(), error) {
	const bufSize = 64 << 10
	reader := bufio.NewReaderSize(src, bufSize)
	magic, err := reader.Peek(6)
	if err != nil && err != io.EOF {
		return nil, nil, err
	}
	switch {
	case bytes.HasPrefix(magic, []byte{0x1f, 0x8b}):
		decoder, err := gzip.NewReader(reader)
		if err != nil {
			return nil, nil, err
		}
		return bufio.NewReaderSize(decoder, bufSize), func() { decoder.Close() }, nil
	case bytes.HasPrefix(magic, []byte{0x28, 0xb5, 0x2f, 0xfd}):
		decoder, err := zstd.NewReader(reader)
		if err != nil {
			return nil, nil, err
		}
		return bufio.NewReaderSize(decoder, bufSize), decoder.Close, nil
	case bytes.HasPrefix(magic, []byte{0xfd, '7', 'z', 'X', 'Z', 0}):
		decoder, err := xz.NewReader(reader)
		if err != nil {
			return nil, nil, err
		}
		return bufio.NewReaderSize(decoder, bufSize), nil, nil
	default:
		return reader, nil, nil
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
