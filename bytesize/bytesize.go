// Copyright 2014 Wei Shen (shenwei356@gmail.com). All rights reserved.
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

// BytesizeRegexp is the regexp object for ByteSize Text. The REGEXP is:
//
//	(?i)^\s*(-?(?:\d+(?:\.\d*)?|\.\d+))\s*([KMGTPEZY]?B|[BKMGTPEZY]|)\s*$
//
// Example:
//
//	data["1234.2 kb"] = 1263820.80    // lower case
//	data["-1234.2 kb"] = -1263820.80  // lower case
//	data[" 1234.2  kb "] = 1263820.80 // space
//	data["1234.2 k"] = 1263820.80     // simple unit
//	data["1234.2 "] = 1234.2          // no unit
//	data[" kb "] = -1                 // illegal value
//	data["- kb"] = -1                 // illegal value
//	data["1234.2 aB"] = -1            // illegal unit
//	data["1234.2 Packages"] = -1      // illegal unit
var BytesizeRegexp = regexp.MustCompile(`(?i)^\s*(-?(?:\d+(?:\.\d*)?|\.\d+))\s*([KMGTPEZY]?B|[BKMGTPEZY]|)\s*$`)

// ErrText is error information for Illegal byte size text
var ErrText = "illegal bytesize text"

// Parse parses ByteSize Text to ByteSize object
//
// Example
//
//	size, err := bytesize.Parse([]byte("1.5 KB"))
//	if err != nil {
//	    fmt.Println(err)
//	}
//	fmt.Printf("%.0f bytes\n", size)
func Parse(sizeText []byte) (ByteSize, error) {
	subs := BytesizeRegexp.FindSubmatch(sizeText)
	if subs == nil {
		return 0, errors.New(ErrText)
	}

	size, err := strconv.ParseFloat(string(subs[1]), 64)
	if err != nil {
		return 0, errors.New(ErrText)
	}
	unit := strings.ToUpper(string(subs[2]))

	switch unit {
	case "B", "":
		size = size * float64(B)
	case "KB", "K":
		size = size * float64(KB)
	case "MB", "M":
		size = size * float64(MB)
	case "GB", "G":
		size = size * float64(GB)
	case "TB", "T":
		size = size * float64(TB)
	case "PB", "P":
		size = size * float64(PB)
	case "EB", "E":
		size = size * float64(EB)
	case "ZB", "Z":
		size = size * float64(ZB)
	case "YB", "Y":
		size = size * float64(YB)
	}

	if math.IsInf(size, 0) {
		return 0, errors.New(ErrText)
	}

	return ByteSize(size), nil
}

// ParseByteSize parses a number with an optional B, K, M, or G suffix.
// Fractions are truncated to whole bytes and negative sizes return zero.
func ParseByteSize(val string) (int, error) {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0, nil
	}
	unit := int64(1)
	number := val
	switch val[len(val)-1] {
	case 'B', 'b':
		number = val[:len(val)-1]
	case 'K', 'k':
		unit, number = 1<<10, val[:len(val)-1]
	case 'M', 'm':
		unit, number = 1<<20, val[:len(val)-1]
	case 'G', 'g':
		unit, number = 1<<30, val[:len(val)-1]
	}
	number = strings.TrimSpace(number)
	if number == "" {
		return 0, nil
	}

	// Plain integers are common and do not need arbitrary-precision scaling.
	if integer, err := strconv.ParseInt(number, 10, strconv.IntSize); err == nil {
		if integer <= 0 {
			return 0, nil
		}
		if integer > int64(^uint(0)>>1)/unit {
			return 0, fmt.Errorf("byte size out of range: %s", val)
		}
		return int(integer * unit), nil
	}

	// Keep the accepted float syntax, then scale exactly before truncating.
	size, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsNaN(size) || math.IsInf(size, 0) {
		return 0, fmt.Errorf("invalid byte size: %s", val)
	}
	if size <= 0 {
		return 0, nil
	}

	var exact big.Rat
	if _, ok := exact.SetString(number); !ok {
		return 0, fmt.Errorf("invalid byte size: %s", val)
	}
	var whole big.Int
	whole.Mul(exact.Num(), big.NewInt(unit))
	whole.Quo(&whole, exact.Denom())
	if !whole.IsInt64() || int64(int(whole.Int64())) != whole.Int64() {
		return 0, fmt.Errorf("byte size out of range: %s", val)
	}
	return int(whole.Int64()), nil
}
