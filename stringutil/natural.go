package stringutil

import "strings"

// compareNatural compares digit runs by magnitude without converting them to integers.
func compareNatural(a, b string, ignoreCase bool) int {
	if ignoreCase {
		a, b = strings.ToLower(a), strings.ToLower(b)
	}
	for len(a) > 0 && len(b) > 0 {
		digitA, digitB := isDigit(a[0]), isDigit(b[0])
		if digitA != digitB {
			// All ASCII digits lie in one contiguous range.
			return int(a[0]) - int(b[0])
		}
		i, j := 1, 1
		for i < len(a) && isDigit(a[i]) == digitA {
			i++
		}
		for j < len(b) && isDigit(b[j]) == digitB {
			j++
		}
		x, y := a[:i], b[:j]
		if digitA {
			x, y = strings.TrimLeft(x, "0"), strings.TrimLeft(y, "0")
			if len(x) != len(y) {
				return len(x) - len(y)
			}
		}
		if cmp := strings.Compare(x, y); cmp != 0 {
			return cmp
		}
		a, b = a[i:], b[j:]
	}
	return strings.Compare(a, b)
}

func isDigit(b byte) bool { return '0' <= b && b <= '9' }
