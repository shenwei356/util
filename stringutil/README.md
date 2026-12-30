# stringutil

String utilities for splitting, escaping, counting, and sorting strings.

## Sort rows by multiple columns

Pass a `[]stringutil.SortType` in priority order. `Index` is the zero-based
column index and must be valid for every row. Each successive key breaks ties
from the preceding keys. The default is ascending text order. Set `Reverse`
on an individual key for descending order.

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

`NewMultiKeySorter` parses numeric columns once and sorts a permutation of
the row indices. Treat the slice returned by `Order` as read-only.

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
