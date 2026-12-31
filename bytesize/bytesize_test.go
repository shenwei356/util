package bytesize

import (
	"math"
	"strings"
	"testing"
)

func TestParseFormattedSize(t *testing.T) {
	for _, b := range []ByteSize{3, 1000, 1024, 1203, 132434, 41234134, 132413241324, 13e15} {
		s := b.String()
		size, err := Parse([]byte(s))
		if err != nil {
			t.Fatalf("Parse(%q): %v", s, err)
		}
		if got := ByteSize(size).String(); got != s {
			t.Errorf("formatting parsed %q produced %q", s, got)
		}
	}
}

func TestParse(t *testing.T) {
	cases := map[string]uint64{
		"1234.2 kb": 1263820, " 1234.2  kb ": 1263820, "1234.2 k": 1263820,
		"1234.2 ": 1234, "1.5 KB": 1536, ".5K": 512, "0YB": 0,
		".000000000000000000001 ZB": 1, "15 EB": 15 << 60,
		"\u2003\t1\u00a0KB\u2003": 1024, "+42": 42, "1e3K": 1000 << 10, "0x1.8p1": 3,
	}
	for input, want := range cases {
		if got, err := Parse([]byte(input)); err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", input, got, err, want)
		}
	}

	for _, input := range []string{"-1234.2 kb", " kb ", "- kb", "1234.2 aB", "1234.2 Packages",
		"1234.2 P.", ".", "1.2.3 KB", "1 K B", "1 2KB", "16 EB", "1 ZB", strings.Repeat("9", 309)} {
		if got, err := Parse([]byte(input)); got != 0 || err == nil || err.Error() != ErrText {
			t.Errorf("Parse(%q) = %d, %v; want 0 and %q", input, got, err, ErrText)
		}
	}
}

func TestParseByteSize(t *testing.T) {
	cases := map[string]uint64{
		"1.5K": 1536, "1.99999999999999999999": 1, "010": 10, "0x1.8p1": 3,
		"1.5 kB": 1536, "2mb": 2 << 20, "1 GB": 1 << 30,
		"1 TB": 1 << 40, "1 TB ": 1 << 40,
		"+42": 42, "1e3": 1000, "1e3K": 1000 << 10, "1\u00a0KB": 1024,
		"17179869183G":             17179869183 << 30,
		"184467440737095516150e-1": math.MaxUint64,
	}
	for input, want := range cases {
		if got, err := ParseByteSize(input); err != nil || got != want {
			t.Errorf("ParseByteSize(%q) = %d, %v; want %d", input, got, err, want)
		}
	}
	for _, input := range []string{"NaN", "+Inf", "-Inf", "17179869184G", "17179869184GB", "1 K B", "1KBB", "1/2K"} {
		if got, err := ParseByteSize(input); got != 0 || err == nil {
			t.Errorf("ParseByteSize(%q) = %d, %v; want 0 and an error", input, got, err)
		}
	}
}

func TestParsersRequireNonNegativeUint64Sizes(t *testing.T) {
	for _, parser := range []struct {
		name  string
		parse func(string) (uint64, error)
	}{
		{"Parse", func(s string) (uint64, error) { return Parse([]byte(s)) }},
		{"ParseByteSize", ParseByteSize},
	} {
		t.Run(parser.name, func(t *testing.T) {
			for _, input := range []string{"", "  ", "B", " k ", "M", "G", "KB", "MB", "GB", "-1", "-1B", "-.1K", "-0"} {
				if got, err := parser.parse(input); got != 0 || err == nil {
					t.Errorf("parse(%q) = %d, %v; want 0 and an error", input, got, err)
				}
			}

			for input, want := range map[string]uint64{
				"0B": 0, "0.9B": 0, "1.9B": 1, "9007199254740993": 9007199254740993,
				"18446744073709551615": math.MaxUint64, "18446744073709551615.9B": math.MaxUint64,
			} {
				if got, err := parser.parse(input); err != nil || got != want {
					t.Errorf("parse(%q) = %d, %v; want %d", input, got, err, want)
				}
			}
			for _, input := range []string{"18446744073709551616", "18446744073709551616.0B"} {
				if got, err := parser.parse(input); got != 0 || err == nil {
					t.Errorf("parse(%q) = %d, %v; want 0 and an error", input, got, err)
				}
			}
		})
	}
}
