package sa

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"testing"
)

func TestSuffixArray(t *testing.T) {
	s := []byte("banana$")
	sa := SuffixArray(s)
	if !reflect.DeepEqual(sa, []int{6, 5, 3, 1, 0, 4, 2}) {
		t.Error("Test failed: TestSuffixArray")
	}
}

func TestSuffixArrayAgainstDirectComparison(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for length := 0; length < 128; length++ {
		text := make([]byte, length)
		want := make([]int, length)
		for i := range text {
			text[i] = []byte{0, 1, 2, 255}[rng.IntN(4)]
			want[i] = i
		}
		slices.SortFunc(want, func(i, j int) int { return bytes.Compare(text[i:], text[j:]) })
		if got := SuffixArray(text); !slices.Equal(got, want) {
			t.Fatalf("suffix array for %x = %v, want %v", text, got, want)
		}
	}
}

func TestSuffixArrayAllocation(t *testing.T) {
	text := make([]byte, 8192)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := SuffixArray(text)
	runtime.ReadMemStats(&after)
	if bytes := after.TotalAlloc - before.TotalAlloc; bytes > 4<<20 {
		t.Errorf("allocated %d bytes for %d bytes of input", bytes, len(text))
	}
	for i, suffix := range got {
		if want := len(text) - i - 1; suffix != want {
			t.Fatalf("suffix %d = %d, want %d", i, suffix, want)
		}
	}
}
