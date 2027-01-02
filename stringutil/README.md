# stringutil

String utilities for splitting, escaping, counting, and sorting strings.

## Sort rows by multiple columns

Pass a `[]stringutil.SortType` in priority order. `Index` is the zero-based
column index and must be valid for every row. Each successive key breaks ties
from the preceding keys. The default is ascending text order. Set `Reverse`
on an individual key for descending order.

Natural sorting compares runs of ASCII digits by numeric value, including runs
longer than an integer can hold. Leading zeros do not break ties. For date keys,
unparseable dates sort after valid dates in ascending order. With
`UserDefined` and `IgnoreCase`, unranked values also compare without regard to case.

This example sorts by group, then by descending numeric score, then by natural
sample ID order. `sort.Stable` preserves the input order of rows tied on all keys.

```go
package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/shenwei356/util/stringutil"
)

func main() {
	rows := [][]string{
		{"B", "100", "sample1"},
		{"A", "20", "sample10"},
		{"A", "3", "sample1"},
		{"A", "20", "sample2"},
	}
	keys := []stringutil.SortType{
		{Index: 0},
		{Index: 1, Number: true, Reverse: true},
		{Index: 2, Natural: true},
	}

	sorter := stringutil.NewMultiKeySorter(rows, keys)
	sort.Stable(sorter)
	// Alternatively, use sorter.SortStable() in place of sort.Stable(sorter).
	for _, i := range sorter.Order() {
		fmt.Println(strings.Join(rows[i], " "))
	}
}
```

Output

```text
A 20 sample2
A 20 sample10
A 3 sample1
B 100 sample1
```

`NewMultiKeySorter` parses numeric columns once. Sorting rearranges the row
indices and leaves `rows` in its original order. In this example, `Order()`
returns `[3, 1, 2, 0]`, so the loop reads `rows[3]` first and follows the
remaining indices in sorted order. Treat the slice returned by `Order()` as
read-only.

Use `sorter.SortStable()` to preserve the original order of tied rows even
after reordering the permutation. It can sort large inputs in parallel.

To use `slices.SortStableFunc`, import `slices` and replace `sort.Stable(sorter)`
and the printing loop with the following code. Do not call `Swap` or
`sort.Stable` on the sorter beforehand: `sorter.Less(i, j)` treats `i` and `j`
as original row indices, which is only correct while the sorter's internal
permutation is the identity. `slices.SortStableFunc` sorts a separate clone, so
the sorter itself is not modified. Remove the `sort` import if it is unused.

```go
order := slices.Clone(sorter.Order())
slices.SortStableFunc(order, func(i, j int) int {
	switch {
	case sorter.Less(i, j):
		return -1
	case sorter.Less(j, i):
		return 1
	default:
		return 0
	}
})
for _, i := range order {
	fmt.Println(strings.Join(rows[i], " "))
}
```

To sort a `MultiKeyStringSliceList` in place with the same rows and keys, replace
the sorter and loop above with the following code.

```go
list := make(stringutil.MultiKeyStringSliceList, len(rows))
for i, row := range rows {
	list[i] = stringutil.MultiKeyStringSlice{SortTypes: &keys, Value: row}
}
sort.Stable(list)
for _, row := range list {
	fmt.Println(strings.Join(row.Value, " "))
}
```
