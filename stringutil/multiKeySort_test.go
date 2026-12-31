package stringutil

import (
	"math"
	"sort"
	"testing"
)

func TestMultiKeySortUnicodeLength(t *testing.T) {
	types := []SortType{{Index: 0}, {Index: 1, Length: true, Reverse: true}, {Index: 2, Number: true}}
	values := [][]string{
		{"A", "中", "3"},
		{"A", "aa", "2"},
		{"A", "a", "1"},
		{"B", "é", "5"},
		{"B", "中文", "6"},
		{"B", "b", "4"},
	}
	list := make(MultiKeyStringSliceList, len(values))
	for i, value := range values {
		list[i] = MultiKeyStringSlice{SortTypes: &types, Value: value}
	}
	sort.Sort(list)
	wantIDs := []string{"2", "1", "3", "6", "4", "5"}
	for i, want := range wantIDs {
		if got := list[i].Value[2]; got != want {
			t.Fatalf("row %d: got ID %s, want %s", i, got, want)
		}
	}
}

func TestMultiKeySortLengthThenText(t *testing.T) {
	types := []SortType{{Index: 0, Length: true}, {Index: 0}}
	list := MultiKeyStringSliceList{
		{SortTypes: &types, Value: []string{"中"}},
		{SortTypes: &types, Value: []string{"aa"}},
		{SortTypes: &types, Value: []string{"é"}},
		{SortTypes: &types, Value: []string{"a"}},
	}
	sort.Sort(list)
	want := []string{"a", "é", "中", "aa"}
	for i, value := range want {
		if got := list[i].Value[0]; got != value {
			t.Fatalf("row %d: got %q, want %q", i, got, value)
		}
	}
}

// TestNumericSortKeys checks both the accepted grammar and the secondary key
// used when invalid values compare equal.
func TestNumericSortKeys(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  float64
	}{
		{"-1,234.5", -1234.5}, {"+1,000,000e-3", 1000}, {".25", .25}, {"1.", 1}, {"1,000.e+2", 1e5},
		{"1_11", 111}, {"1_000.2_5", 1000.25}, {"1e1_0", 1e10}, {"0x1_0", 16}, {"0X_FF", 255},
		{"0b1_0", 2}, {"0B_11", 3}, {"0o1_0", 8}, {"-0O7_0", -56}, {"0X1_0p+1", 32},
		{"0x1p4", 16}, {"-0X1.8P+1", -3}, {"0xFF", 255}, {"+0B101", 5}, {"-0o10", -8}, {"010", 10},
		{"Inf", math.Inf(1)}, {"+inf", math.Inf(1)}, {"-Infinity", math.Inf(-1)},
	} {
		if got := numericSortKey(tc.input); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.input, got, tc.want)
		}
	}
	for _, input := range []string{"1__11", "_1", "1_", "0x", "0o8", "0b102", "0x1_", "0B__1", "1_0,000", "0x1p1024", "0x10000000000000000", "NaN", "1e309", "1,2", "1,23,456", "1234,567", "1.2,345", "1e1,000", ",123", "1,000,", ""} {
		if !math.IsNaN(numericSortKey(input)) {
			t.Errorf("accepted %q as a number", input)
		}
	}
}

// Exercise identical ordering with on-demand and cached numeric keys.
func TestMultiKeyNumericOrder(t *testing.T) {
	rows := [][]string{
		{"1__2", "z"}, {"1,2", "a"}, {"1.7976931348623157e308", "max"}, {"1,000", "grouped"},
		{"20", "plain"}, {"-Inf", "low"}, {"+Inf", "high"}, {"NaN", "n"},
		{"0x1p4", "c"}, {"1_6", "b"}, {"0b10000", "d"}, {"0o20", "e"}, {"0x10", "f"},
	}
	for _, reverse := range []bool{false, true} {
		types := []SortType{{Index: 0, Number: true, Reverse: reverse}, {Index: 1}}
		list := make(MultiKeyStringSliceList, len(rows))
		for i, row := range rows {
			list[i] = MultiKeyStringSlice{SortTypes: &types, Value: row}
		}
		cached := NewMultiKeySorter(rows, types)
		sort.Sort(list)
		sort.Sort(cached)
		want := []string{"low", "b", "c", "d", "e", "f", "plain", "grouped", "max", "high", "a", "n", "z"}
		if reverse {
			want = []string{"a", "n", "z", "high", "max", "grouped", "plain", "b", "c", "d", "e", "f", "low"}
		}
		for i, id := range want {
			if a, b := list[i].Value[1], rows[cached.Order()[i]][1]; a != id || b != id {
				t.Fatalf("reverse=%v row %d: direct %s, cached %s, want %s", reverse, i, a, b, id)
			}
		}
	}
}

func TestMultiKeySortNaturalTiesAndLargeNumbers(t *testing.T) {
	rows := [][]string{{"02", "20"}, {"2", "1"}, {"150000000000000000000", "0"}, {"10", "0"}}
	keys := []SortType{{Index: 0, Natural: true}, {Index: 1, Number: true}}
	indexed := NewMultiKeySorter(rows, keys)
	direct := make(MultiKeyStringSliceList, len(rows))
	for i, row := range rows {
		direct[i] = MultiKeyStringSlice{SortTypes: &keys, Value: row}
	}
	if indexed.Less(0, 1) || !indexed.Less(1, 0) || indexed.Less(2, 0) {
		t.Fatal("natural comparison must honor later keys and compare large digit runs numerically")
	}
	sort.Stable(indexed)
	sort.Stable(direct)
	for i, want := range []int{1, 0, 3, 2} {
		if indexed.Order()[i] != want || direct[i].Value[0] != rows[want][0] {
			t.Fatalf("row %d: indexed order %v, direct row %v", i, indexed.Order(), direct[i].Value)
		}
	}
}

func TestMultiKeySortFallbacks(t *testing.T) {
	for _, tt := range []struct {
		name string
		key  SortType
		rows [][]string
	}{
		{"invalid dates after valid", SortType{Index: 0, Date: true}, [][]string{{"bad", "1"}, {"2025-01-01", "0"}}},
		{"case-insensitive unranked ties", SortType{Index: 0, UserDefined: true, IgnoreCase: true, Levels: map[string]int{"known": 0}}, [][]string{{"A", "2"}, {"a", "1"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMultiKeySorter(tt.rows, []SortType{tt.key, {Index: 1, Number: true}})
			sort.Stable(s)
			if s.Order()[0] != 1 {
				t.Fatalf("order = %v, want [1 0]", s.Order())
			}
		})
	}
}

func TestMultiKeySorterSortStable(t *testing.T) {
	groups := []string{"B", "a", "A", "b"}
	numbers := []string{"1", "01", "2", "NaN", "bad"}
	// Exercise quicksort with many ties and enough rows for parallel sorting.
	rows := make([][]string, 20000)
	for i := range rows {
		rows[i] = []string{groups[i%len(groups)], numbers[i%len(numbers)]}
	}
	for _, reverse := range []bool{false, true} {
		keys := []SortType{{Index: 0, IgnoreCase: true}, {Index: 1, Number: true, Reverse: reverse}}
		want := NewMultiKeySorter(rows, keys)
		sort.Stable(want)

		got := NewMultiKeySorter(rows, keys)
		// SortStable must use original indices as the tie-breaker.
		for i := 0; i < got.Len()/2; i++ {
			got.Swap(i, got.Len()-1-i)
		}
		got.SortStable()
		for i, row := range want.Order() {
			if got.Order()[i] != row {
				t.Fatalf("reverse=%v at position %d: got row %d, want %d", reverse, i, got.Order()[i], row)
			}
		}
	}
}
