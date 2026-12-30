package bytesize

import (
	"strconv"
	"strings"
	"testing"
)

// test Right cases
func Test1(t *testing.T) {
	bytes := []ByteSize{3, 1000, 1024, 1203, 132434, 41234134, 132413241324, 13e15}

	data := make(map[ByteSize]string)
	for _, b := range bytes {
		// 132434 : "129.33 KB"
		data[b] = b.String()
	}
	for _, s := range data {
		// size == 132433.92
		size, err := Parse([]byte(s))

		if err != nil && err.Error() != ErrText {
			t.Error("UNKNOWN ERROR TYPE")
		}

		// size == "129.33 KB"
		if s != size.String() {
			t.Error("FAILED")
		}
	}
}

// test more
func Test2(t *testing.T) {

	data := make(map[string]ByteSize)
	data["1234.2 kb"] = 1263820.80     // lower case
	data["-1234.2 kb"] = -1263820.80   // lower case
	data[" 1234.2  kb  "] = 1263820.80 // space
	data["1234.2 k"] = 1263820.80      // simple unit
	data["1234.2 "] = 1234.2           // no unit
	data[" kb "] = -1                  // illegal value
	data["- kb"] = -1                  // illegal value
	data["1234.2 aB"] = -1             // illegal unit
	data["1234.2 Packages"] = -1       // illegal unit
	data["1234.2 P."] = -1             // illegal unit

	for s, info := range data {
		size, err := Parse([]byte(s))
		if err != nil {
			// fmt.Printf("%s\t%s\n", s, err)
			if err.Error() != ErrText || info != -1 {
				t.Error("unknown error type or test sample error")
			}
		} else { // check value
			if size != info {
				t.Error("value error")
			}
		}
		// fmt.Printf("%s\t%.2f\t%.2f\n", s, info, size)
	}
}

func TestParseRejectsMalformedAndOverflowingSizes(t *testing.T) {
	for _, input := range []string{".", "1.2.3 KB", strings.Repeat("9", 309), "1" + strings.Repeat("0", 300) + "YB"} {
		if _, err := Parse([]byte(input)); err == nil {
			t.Errorf("Parse accepted %q", input)
		}
	}
}

func TestParseByteSizeLimits(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	maxText := strconv.Itoa(maxInt)
	aboveMax := strconv.FormatUint(uint64(maxInt)+1, 10)
	for _, input := range []string{"NaN", "+Inf", "-Inf", aboveMax, "999999999999G"} {
		if _, err := ParseByteSize(input); err == nil {
			t.Errorf("ParseByteSize accepted %q", input)
		}
	}
	cases := map[string]int{maxText: maxInt, "1.5K": 1536, "1.99999999999999999999": 1, "-1": 0, "010": 10, "0x1.8p1": 3}
	if strconv.IntSize == 64 {
		v := int64(9007199254740993)
		cases["9007199254740993"] = int(v)
	}
	for input, want := range cases {
		if got, err := ParseByteSize(input); err != nil || got != want {
			t.Errorf("ParseByteSize(%q) = %d, %v; want %d", input, got, err, want)
		}
	}
}
