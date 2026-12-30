package stringutil

import "testing"

func TestUnEscaperBackslash(t *testing.T) {
	unescape := UnEscaper()
	if got := unescape(`\\n\n\q`); got != "\\n\n\\q" {
		t.Errorf("unescaped %q, want %q", got, "\\n\n\\q")
	}
}
