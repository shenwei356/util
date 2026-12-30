package byteutil

import "testing"

func TestSubSlice(t *testing.T) {
	s := []byte("0123456789")
	if true &&
		string(SubSlice(s, 0, 0)) == "0123456789" &&
		string(SubSlice(s, 0, 1)) == "0" &&
		string(SubSlice(s, 1, 2)) == "1" &&
		string(SubSlice(s, -2, -1)) == "8" &&
		string(SubSlice(s, len(s)-1, len(s))) == "9" &&
		string(SubSlice(s, -1, 0)) == "9" && // different from python
		string(SubSlice(s, 7, -1)) == "78" &&
		true {
	} else {
		t.Error("SubSlice error")
	}
}

func TestSubSliceBounds(t *testing.T) {
	s := []byte("abcd")
	for _, tt := range []struct {
		start, end int
		want       string
	}{
		{-3, 3, "bc"}, {5, 0, ""}, {2, -3, ""}, {-20, -10, ""}, {-1, 0, "d"}, {0, 0, "abcd"},
	} {
		if got := string(SubSlice(s, tt.start, tt.end)); got != tt.want {
			t.Errorf("SubSlice(%d,%d) = %q, want %q", tt.start, tt.end, got, tt.want)
		}
	}
}

func TestByteSetsIncludeNUL(t *testing.T) {
	data := []byte("a\x00b\x00c")
	if got := CountBytes(data, []byte{0}); got != 2 {
		t.Errorf("CountBytes returned %d, want 2", got)
	}
	parts := Split(data, []byte{0})
	if len(parts) != 3 || string(parts[0]) != "a" || string(parts[1]) != "b" || string(parts[2]) != "c" {
		t.Errorf("Split returned %q", parts)
	}
}
