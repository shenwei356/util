// Copyright 2014-2027 Wei Shen (shenwei356@gmail.com). All rights reserved.
// Use of this source code is governed by a MIT-license
// that can be found in the LICENSE file.

// Package bytesize provides a way to show readable values of byte size
// by reediting the code from http://golang.org/doc/effective_go.html.
// It could also parsing byte size text to ByteSize object.
package bytesize

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// ByteSize stands for byte size. Division operation is needed, so it uses float64 instead of uint64
type ByteSize float64

// const for bytesize. B is also specified.
const (
	B ByteSize = 1 << (10 * iota)
	KB
	MB
	GB
	TB
	PB
	EB
	ZB
	YB
)

// FullUnit decides output "10 GB" (true) or "10 G" (false).
var FullUnit = true

// Print readable values of byte size
func (b ByteSize) String() string {
	if FullUnit {
		switch {
		case b >= YB:
			return fmt.Sprintf("%.2f YB", b/YB)
		case b >= ZB:
			return fmt.Sprintf("%.2f ZB", b/ZB)
		case b >= EB:
			return fmt.Sprintf("%.2f EB", b/EB)
		case b >= PB:
			return fmt.Sprintf("%.2f PB", b/PB)
		case b >= TB:
			return fmt.Sprintf("%.2f TB", b/TB)
		case b >= GB:
			return fmt.Sprintf("%.2f GB", b/GB)
		case b >= MB:
			return fmt.Sprintf("%.2f MB", b/MB)
		case b >= KB:
			return fmt.Sprintf("%.2f KB", b/KB)
		}
		return fmt.Sprintf("%.2f B", b)
	}

	switch {
	case b >= YB:
		return fmt.Sprintf("%.2f Y", b/YB)
	case b >= ZB:
		return fmt.Sprintf("%.2f Z", b/ZB)
	case b >= EB:
		return fmt.Sprintf("%.2f E", b/EB)
	case b >= PB:
		return fmt.Sprintf("%.2f P", b/PB)
	case b >= TB:
		return fmt.Sprintf("%.2f T", b/TB)
	case b >= GB:
		return fmt.Sprintf("%.2f G", b/GB)
	case b >= MB:
		return fmt.Sprintf("%.2f M", b/MB)
	case b >= KB:
		return fmt.Sprintf("%.2f K", b/KB)
	}
	return fmt.Sprintf("%.2f", b)
}

// BytesizeRegexp matches the plain decimal form of a byte size with an optional unit.
var BytesizeRegexp = regexp.MustCompile(`(?i)^\s*((?:\d+(?:\.\d*)?|\.\d+))\s*([KMGTPEZY]?B|[BKMGTPEZY]|)\s*$`)

// ErrText is the error message for invalid byte size text.
var ErrText = "illegal bytesize text"

// Parse parses a non-negative number with an optional binary unit from B to YB.
// Unit letters are case-insensitive, and the trailing B is optional.
// Whitespace is allowed around the input and between the number and unit.
// Fractional bytes are truncated. A missing number or overflow returns an error.
//
// Example
//
//	size, err := bytesize.Parse([]byte("1.5 KB"))
//	if err != nil {
//	    fmt.Println(err)
//	}
//	fmt.Printf("%d bytes\n", size)
func Parse(sizeText []byte) (uint64, error) {
	val := strings.TrimSpace(string(sizeText))
	n := len(val)
	if n == 0 {
		return 0, errors.New(ErrText)
	}
	if val[n-1] == 'B' || val[n-1] == 'b' {
		n--
	}

	var shift uint
	if n > 0 {
		// A unit prefix must touch the trailing B when both are present.
		unit := val[n-1]
		if unit >= 'a' && unit <= 'z' {
			unit -= 'a' - 'A'
		}
		if i := strings.IndexByte("KMGTPEZY", unit); i >= 0 {
			shift = 10 * uint(i+1)
			n--
		}
	}
	size, err := parseBytes(strings.TrimSpace(val[:n]), shift)
	if err != nil {
		return 0, errors.New(ErrText)
	}
	return size, nil
}

// ParseByteSize parses a byte size using Parse.
//
// Deprecated: Use Parse for new code.
func ParseByteSize(val string) (uint64, error) {
	return Parse([]byte(val))
}

// parseBytes scales by 2^shift before truncating to whole bytes.
func parseBytes(number string, shift uint) (uint64, error) {
	if number == "" || number[0] == '-' {
		return 0, fmt.Errorf("invalid byte size: %q", number)
	}

	// Parse integers as decimal even when they have leading zeros.
	digits := strings.TrimPrefix(number, "+")
	integer, err := strconv.ParseUint(digits, 10, 64)
	if err == nil && integer > math.MaxUint64>>shift {
		return 0, fmt.Errorf("byte size out of range: %s", number)
	}
	if err == nil {
		return integer << shift, nil
	}
	// ParseUint can report overflow before it reaches a decimal point or exponent.
	if errors.Is(err, strconv.ErrRange) && strings.IndexFunc(digits, func(r rune) bool {
		return r < '0' || r > '9'
	}) < 0 {
		return 0, fmt.Errorf("byte size out of range: %s", number)
	}

	// Validate float syntax before using a rational to avoid rounding at uint64 limits.
	value, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid byte size: %q", number)
	}
	if value == 0 {
		// Even the largest unit cannot turn a float64 underflow into a whole byte.
		return 0, nil
	}
	var exact big.Rat
	if _, ok := exact.SetString(number); !ok {
		return 0, fmt.Errorf("invalid byte size: %q", number)
	}
	var whole big.Int
	whole.Lsh(exact.Num(), shift)
	whole.Quo(&whole, exact.Denom())
	if !whole.IsUint64() {
		return 0, fmt.Errorf("byte size out of range: %s", number)
	}
	return whole.Uint64(), nil
}
