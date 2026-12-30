package stringutil

import (
	"sort"
	"testing"
)

func TestString2ByteSliceNaturalOrder(t *testing.T) {
	oldOrder, oldCase := NaturalOrder, IgnoreCase
	t.Cleanup(func() { NaturalOrder, IgnoreCase = oldOrder, oldCase })
	NaturalOrder, IgnoreCase = true, true
	list := String2ByteSliceList{{Key: "sample02"}, {Key: "SAMPLE2"}, {Key: "sample10"}}
	reverse := ReversedString2ByteSliceList{list}
	if list.Less(0, 0) || list.Less(0, 1) || list.Less(1, 0) || reverse.Less(0, 1) || reverse.Less(1, 0) {
		t.Error("equal keys compare less")
	}
	sort.Stable(reverse)
	if list[0].Key != "sample10" || list[1].Key != "sample02" || list[2].Key != "SAMPLE2" {
		t.Fatalf("unexpected descending order: %v", list)
	}
}
