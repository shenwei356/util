package cliutil

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/spf13/cobra"
)

func TestGetFlagRune(t *testing.T) {
	if value := os.Getenv("UTIL_TEST_FLAG_RUNE"); value != "" {
		var cmd cobra.Command
		cmd.Flags().String("letter", value, "")
		if got := GetFlagRune(&cmd, "letter"); value == "é" && got != 'é' {
			t.Fatalf("rune = %q", got)
		}
		return
	}
	for _, value := range []string{"é", "ab"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestGetFlagRune$")
		cmd.Env = append(os.Environ(), "UTIL_TEST_FLAG_RUNE="+value)
		out, err := cmd.CombinedOutput()
		if value == "é" && err != nil {
			t.Fatalf("Unicode rune rejected: %v, %s", err, out)
		}
		if value == "ab" && (err == nil || !bytes.Contains(out, []byte("must be one Unicode character"))) {
			t.Fatalf("multiple runes: error %v, output %s", err, out)
		}
	}
}
