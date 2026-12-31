package stringutil

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/araddon/dateparse"
	"github.com/twotwotwo/sorts"
)

// SortType defines the sort type
type SortType struct {
	Index       int
	IgnoreCase  bool
	Natural     bool // natural order
	Number      bool // Decimal, prefixed integer, hex float, or signed infinity.
	Date        bool
	Length      bool // number of Unicode code points
	UserDefined bool
	Reverse     bool
	Levels      map[string]int
}

// MultiKeyStringSlice sort [][]string by multiple keys
type MultiKeyStringSlice struct {
	SortTypes *[]SortType
	Value     []string
}

// MultiKeyStringSliceList is slice of MultiKeyStringSlice
type MultiKeyStringSliceList []MultiKeyStringSlice

func (list MultiKeyStringSliceList) Len() int { return len(list) }
func (list MultiKeyStringSliceList) Swap(i, j int) {
	list[i], list[j] = list[j], list[i]
}

func (list MultiKeyStringSliceList) Less(i, j int) bool {
	return lessByKeys(*list[i].SortTypes, list[i].Value, list[j].Value, nil, i, j)
}

// MultiKeySorter implements sort.Interface by permuting row indices.
// The input rows stay in place. Do not modify their values while sorting.
type MultiKeySorter struct {
	rows    [][]string
	types   []SortType
	order   []int
	numbers [][]float64 // Per-key values indexed by original row number.
}

// NewMultiKeySorter parses each numeric column once, using eight bytes per
// row per distinct numeric column. Sort the result and read its Order.
//
// Numeric keys use float64 precision. Go digit separators are accepted.
// Decimal numbers may instead use comma-grouped thousands.
// Integers with 0b, 0o or 0x prefixes accept a sign and a 64-bit
// magnitude. Leading zeros alone are decimal. Hex floats require a p exponent.
// Inf and Infinity accept either sign. NaN, malformed values and overflow
// sort after +Inf in ascending order. Equal keys defer to the next key.
func NewMultiKeySorter(rows [][]string, types []SortType) *MultiKeySorter {
	s := &MultiKeySorter{
		rows: rows, types: append([]SortType(nil), types...),
		order: make([]int, len(rows)), numbers: make([][]float64, len(types)),
	}
	for i := range rows {
		s.order[i] = i
	}
	parsed := make(map[int][]float64)
	for k, t := range types {
		if !t.Number || t.Length || t.Natural {
			continue
		}
		values, ok := parsed[t.Index]
		if !ok {
			values = make([]float64, len(rows))
			for i, row := range rows {
				values[i] = numericSortKey(row[t.Index])
			}
			parsed[t.Index] = values
		}
		s.numbers[k] = values
	}
	return s
}

// Order returns the current permutation of the original row indices.
// The returned slice belongs to the sorter and must be treated as read-only.
func (s *MultiKeySorter) Order() []int { return s.order }

func (s *MultiKeySorter) Len() int      { return len(s.order) }
func (s *MultiKeySorter) Swap(i, j int) { s.order[i], s.order[j] = s.order[j], s.order[i] }
func (s *MultiKeySorter) Less(i, j int) bool {
	return s.lessRows(s.order[i], s.order[j])
}

func (s *MultiKeySorter) lessRows(a, b int) bool {
	return lessByKeys(s.types, s.rows[a], s.rows[b], s.numbers, a, b)
}

// SortStable sorts the row permutation, breaking ties by the original row
// index even if the permutation has already been reordered. It can use
// multiple CPUs for large inputs.
func (s *MultiKeySorter) SortStable() {
	sorts.Quicksort(multiKeyInputOrder{s})
}

type multiKeyInputOrder struct {
	*MultiKeySorter
}

func (s multiKeyInputOrder) Less(i, j int) bool {
	a, b := s.order[i], s.order[j]
	if a < b {
		// The earlier row goes first unless the later row has a smaller key.
		return !s.lessRows(b, a)
	}
	return s.lessRows(a, b)
}

// Both entry points use the same comparison rules. The legacy list parses
// numbers on demand because its rows can be modified between comparisons.
func lessByKeys(types []SortType, left, right []string, numbers [][]float64, i, j int) bool {
	var v int
	var a, b int
	var okA, okB bool
	for k, t := range types {
		if t.Length {
			a = utf8.RuneCountInString(left[t.Index])
			b = utf8.RuneCountInString(right[t.Index])
			if a < b {
				v = -1
			} else if a == b {
				v = 0
			} else {
				v = 1
			}
		} else if t.Natural {
			v = compareNatural(left[t.Index], right[t.Index], t.IgnoreCase)
		} else if t.Number {
			var x, y float64
			if numbers == nil {
				x, y = numericSortKey(left[t.Index]), numericSortKey(right[t.Index])
			} else {
				x, y = numbers[k][i], numbers[k][j]
			}
			// NaN marks non-numbers, which sort after even positive infinity.
			switch {
			case x < y:
				v = -1
			case x > y:
				v = 1
			case x == y:
				v = 0
			case math.IsNaN(x) && math.IsNaN(y):
				v = 0
			case math.IsNaN(x):
				v = 1
			default:
				v = -1
			}
		} else if t.Date {
			ta, errA := dateparse.ParseLocal(left[t.Index])
			tb, errB := dateparse.ParseLocal(right[t.Index])
			switch {
			case errA != nil && errB != nil:
				v = 0
			case errA != nil:
				v = 1
			case errB != nil:
				v = -1
			default:
				v = ta.Compare(tb)
			}
		} else if t.UserDefined {
			x, y := left[t.Index], right[t.Index]
			if t.IgnoreCase {
				x, y = strings.ToLower(x), strings.ToLower(y)
			}
			a, okA = t.Levels[x]
			b, okB = t.Levels[y]
			switch {
			case !okA && !okB:
				v = strings.Compare(x, y)
			case !okA:
				v = 1
			case !okB || a < b:
				v = -1
			case a > b:
				v = 1
			default:
				v = 0
			}
		} else {
			if t.IgnoreCase {
				v = strings.Compare(strings.ToLower(left[t.Index]),
					strings.ToLower(right[t.Index]))
			} else {
				v = strings.Compare(left[t.Index], right[t.Index])
			}
		}

		if v == 0 {
		} else if v < 0 {
			return !t.Reverse
		} else {
			return t.Reverse
		}
	}
	return false
}

// Validate grouping before removing commas, including in scientific notation.
var groupedDecimal = regexp.MustCompile(`^[+-]?\d{1,3}(,\d{3})+(\.\d*)?([eE][+-]?\d+)?$`)

// numericSortKey reserves NaN for non-numbers so both infinities remain valid keys.
func numericSortKey(s string) float64 {
	if strings.Contains(s, ",") {
		if !groupedDecimal.MatchString(s) {
			return math.NaN()
		}
		s = strings.ReplaceAll(s, ",", "")
	}

	magnitude := s
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		magnitude = s[1:]
	}
	if len(magnitude) > 2 && magnitude[0] == '0' {
		// Limit base inference to explicit prefixes so 010 still means ten.
		switch magnitude[1] {
		case 'b', 'B', 'o', 'O', 'x', 'X':
			if !strings.ContainsAny(magnitude, "pP") {
				n, err := strconv.ParseUint(magnitude, 0, 64)
				if err != nil {
					return math.NaN()
				}
				if s[0] == '-' {
					return -float64(n)
				}
				return float64(n)
			}
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return v
}
