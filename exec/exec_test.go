package exec

import (
	"fmt"
	"io"
	"os"
	stdexec "os/exec"
	"strings"
	"testing"
	"time"
)

func TestCommandQuotedFragments(t *testing.T) {
	if _, err := Command("'"); err == nil {
		t.Fatal("unclosed quote was accepted")
	}
	cmd, err := Command(`tool "a"b '' "c d"`)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%q", cmd.Args); got != `["tool" "ab" "" "c d"]` {
		t.Fatalf("args = %s", got)
	}
}

// Re-enter the test binary so the channel tests need no external utilities.
func TestChannelChild(t *testing.T) {
	switch os.Getenv("UTIL_EXEC_TEST_CHILD") {
	case "exit":
		// Exit without reading stdin.
	case "copy":
		if _, err := io.Copy(os.Stdout, os.Stdin); err != nil {
			os.Exit(1)
		}
	case "lines":
		fmt.Fprint(os.Stdout, strings.Repeat("a\n", 10000), "final")
		fmt.Fprint(os.Stderr, strings.Repeat("b\n", 10000), "final")
	default:
		return
	}
	os.Exit(0)
}

func channelChild(t *testing.T, mode string) *Cmd {
	t.Helper()
	cmd := &Cmd{Cmd: stdexec.Command(os.Args[0], "-test.run=^TestChannelChild$")}
	cmd.Env = append(os.Environ(), "UTIL_EXEC_TEST_CHILD="+mode)
	return cmd
}

func TestStdinChannelClosesPipe(t *testing.T) {
	cmd := channelChild(t, "copy")
	in, err := cmd.StdinChannel()
	if err != nil {
		t.Fatal(err)
	}
	in <- "hello\n"
	close(in)
	var out strings.Builder
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil || out.String() != "hello\n" {
			t.Fatalf("output %q, wait error %v", out.String(), err)
		}
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		<-done
		t.Fatal("child did not receive EOF")
	}
}

func TestOutputChannelsDrainAfterRun(t *testing.T) {
	cmd := channelChild(t, "lines")
	stdout, err := cmd.StdoutChannel()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrChannel()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ch   chan string
		line string
	}{{stdout, "a\n"}, {stderr, "b\n"}} {
		for i := 0; i < 10000; i++ {
			if got := <-tc.ch; got != tc.line {
				t.Fatalf("line %d: got %q, want %q", i, got, tc.line)
			}
		}
		if got := <-tc.ch; got != "final" {
			t.Fatalf("final line = %q", got)
		}
		if _, ok := <-tc.ch; ok {
			t.Fatal("channel still open")
		}
	}
}

func TestOutputChannelClosesOnStartFailure(t *testing.T) {
	cmd := &Cmd{Cmd: stdexec.Command(os.Args[0], "-test.run=^TestChannelChild$")}
	cmd.Dir = t.TempDir() + string(os.PathSeparator) + "missing"
	stderr, err := cmd.StderrChannel()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cmd.Output(); err == nil {
		t.Fatal("started with a missing working directory")
	}
	select {
	case _, ok := <-stderr:
		if ok {
			t.Fatal("received output from a failed start")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("stderr channel did not close")
	}
}

func TestStdinProducerCanStopOnChildExit(t *testing.T) {
	cmd := channelChild(t, "exit")
	input, stopped, err := cmd.StdinChannelWithDone()
	if err != nil {
		t.Fatal(err)
	}
	producer := make(chan struct{})
	go func() {
		defer close(producer)
		defer close(input)
		for {
			select {
			case input <- "hello\n":
			case <-stopped:
				return
			}
		}
	}()
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-producer:
	case <-time.After(10 * time.Second):
		t.Fatal("producer still blocked after the command exited")
	}
}
