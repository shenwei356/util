// Package exec wraps os/exec with command string parsing and channel I/O.
//
// This package is experimental.
package exec

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"strings"
)

type Cmd struct {
	*exec.Cmd

	stdinStop chan struct{}
}

// Command parses an executable name and arguments with single or double quotes.
func Command(name string) (*Cmd, error) {
	path, argv, err := parseCommandName(name)
	if err != nil {
		return nil, err
	}
	return &Cmd{Cmd: exec.Command(path, argv...)}, nil
}

func (c *Cmd) Start() error {
	err := c.Cmd.Start()
	if err != nil && c.Process == nil {
		c.finishChannels()
	}
	return err
}

func (c *Cmd) Wait() error {
	err := c.Cmd.Wait()
	if c.ProcessState != nil {
		c.finishChannels()
	}
	return err
}

func (c *Cmd) Run() error {
	if err := c.Start(); err != nil {
		return err
	}
	return c.Wait()
}

func (c *Cmd) Output() ([]byte, error) {
	if c.Stdout != nil {
		// Still release channel bridges when os/exec rejects the call.
		defer c.finishChannels()
		return c.Cmd.Output()
	}
	output, err := c.Cmd.Output()
	c.finishChannels()
	return output, err
}

func (c *Cmd) CombinedOutput() ([]byte, error) {
	if c.Stdout != nil || c.Stderr != nil {
		defer c.finishChannels()
		return c.Cmd.CombinedOutput()
	}
	output, err := c.Cmd.CombinedOutput()
	c.finishChannels()
	return output, err
}

func (c *Cmd) finishChannels() {
	if c.stdinStop != nil {
		close(c.stdinStop)
		c.stdinStop = nil
	}
	if stdout, ok := c.Stdout.(*lineOutput); ok {
		stdout.finish()
	}
	if stderr, ok := c.Stderr.(*lineOutput); ok {
		stderr.finish()
	}
}

// StdoutChannel returns standard output as lines, including their line endings.
func (c *Cmd) StdoutChannel() (chan string, error) {
	if c.Stdout != nil {
		return nil, errors.New("exec: Stdout already set")
	}
	if c.Process != nil {
		return nil, errors.New("exec: StdoutChannel after process started")
	}
	writer, lines := newLineOutput()
	c.Stdout = writer
	return lines, nil
}

// StderrChannel returns standard error as lines, including their line endings.
func (c *Cmd) StderrChannel() (chan string, error) {
	if c.Stderr != nil {
		return nil, errors.New("exec: Stderr already set")
	}
	if c.Process != nil {
		return nil, errors.New("exec: StderrChannel after process started")
	}
	writer, lines := newLineOutput()
	c.Stderr = writer
	return lines, nil
}

// StdinChannel returns a channel for writing standard input. Close the channel
// to deliver EOF after the last write. Use StdinChannelWithDone when the
// command can stop reading before the producer finishes.
func (c *Cmd) StdinChannel() (chan string, error) {
	ch, _, err := c.StdinChannelWithDone()
	return ch, err
}

// StdinChannelWithDone also returns a signal that closes when the input
// bridge stops. Select on the signal while sending to avoid a blocked producer.
func (c *Cmd) StdinChannelWithDone() (chan string, <-chan struct{}, error) {
	pipe, err := c.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	ch := make(chan string, 100)
	stop, done := make(chan struct{}), make(chan struct{})
	c.stdinStop = stop
	go func() {
		defer close(done)
		defer pipe.Close()
		for {
			select {
			case str, ok := <-ch:
				if !ok {
					return
				}
				if _, err := io.WriteString(pipe, str); err != nil {
					return
				}
			case <-stop:
				return
			}
		}
	}()
	return ch, done, nil
}

// lineOutput lets os/exec drain the pipe before Wait returns, even when the
// caller reads the channel later. Pending lines are buffered in memory.
type lineOutput struct {
	pending chan string
	partial bytes.Buffer
}

func newLineOutput() (*lineOutput, chan string) {
	output := &lineOutput{pending: make(chan string)}
	lines := make(chan string, 100)
	go func(input <-chan string) {
		defer close(lines)
		var queue []string
		for input != nil || len(queue) != 0 {
			var send chan<- string
			var next string
			if len(queue) != 0 {
				send, next = lines, queue[0]
			}
			select {
			case line, ok := <-input:
				if !ok {
					input = nil
				} else {
					queue = append(queue, line)
				}
			case send <- next:
				queue[0] = ""
				queue = queue[1:]
				if len(queue) == 0 {
					queue = nil
				}
			}
		}
	}(output.pending)
	return output, lines
}

func (o *lineOutput) Write(p []byte) (int, error) {
	size := len(p)
	for len(p) != 0 {
		end := bytes.IndexByte(p, '\n') + 1
		if end == 0 {
			o.partial.Write(p)
			break
		}
		if o.partial.Len() == 0 {
			o.pending <- string(p[:end])
		} else {
			o.partial.Write(p[:end])
			o.pending <- o.partial.String()
			o.partial.Reset()
		}
		p = p[end:]
	}
	return size, nil
}

func (o *lineOutput) finish() {
	if o.pending == nil {
		return
	}
	if o.partial.Len() != 0 {
		o.pending <- o.partial.String()
		o.partial = bytes.Buffer{}
	}
	close(o.pending)
	o.pending = nil
}

// Quoted and unquoted fragments of the same argument share one buffer.
func parseCommandName(name string) (string, []string, error) {
	var quotation byte
	var word strings.Builder
	var argv []string
	haveWord := false
	for i := 0; i < len(name); i++ {
		b := name[i]
		switch {
		case quotation != 0:
			if b == quotation {
				quotation = 0
			} else {
				word.WriteByte(b)
			}
		case b == '\'' || b == '"':
			quotation = b
			haveWord = true
		case b == ' ' || b == '\t' || b == '\n' || b == '\r':
			if haveWord {
				argv = append(argv, word.String())
				word.Reset()
				haveWord = false
			}
		default:
			word.WriteByte(b)
			haveWord = true
		}
	}
	if quotation != 0 {
		return "", nil, errors.New("unclosed quote")
	}
	if haveWord {
		argv = append(argv, word.String())
	}
	if len(argv) == 0 || argv[0] == "" {
		return "", nil, errors.New("no command given")
	}
	return argv[0], argv[1:], nil
}
