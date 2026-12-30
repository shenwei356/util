package stringutil

import (
	"strconv"
	"testing"
)

func TestUnEscaperBackslash(t *testing.T) {
	unescape := UnEscaper()
	if got := unescape(`\\n\n\q`); got != "\\n\n\\q" {
		t.Errorf("unescaped %q, want %q", got, "\\n\n\\q")
	}
}

//go:noinline
func decimalBytes(n int) []byte {
	return Str2Bytes("abcdef" + strconv.Itoa(n))
}

func TestStr2BytesKeepsStringAlive(t *testing.T) {
	first := decimalBytes(123)
	second := decimalBytes(987)
	if string(first) != "abcdef123" || string(second) != "abcdef987" {
		t.Fatalf("views = %q, %q", first, second)
	}
}
