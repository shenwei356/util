package math

import (
	"math"
	"testing"
)

func TestRound(t *testing.T) {
	for _, tt := range []struct {
		value  float64
		digits int
		want   float64
	}{
		{-1.26, 1, -1.3}, {-1.24, 1, -1.2}, {-1.25, 1, -1.3}, {1.25, 1, 1.3}, {-125, -1, -130}, {1, 400, 1},
		{7.210583730227324, 16, 7.210583730227324},
		{2.7579486512854654, 15, 2.757948651285465},
		{math.SmallestNonzeroFloat64, 323, 0},
		{math.SmallestNonzeroFloat64, 324, math.SmallestNonzeroFloat64},
		{6.384063459750154e-300, 300, 6e-300}, {-1, -400, math.Copysign(0, -1)},
	} {
		got := Round(tt.value, tt.digits)
		if got != tt.want || math.Signbit(got) != math.Signbit(tt.want) {
			t.Errorf("Round(%v,%d) = %v, want %v", tt.value, tt.digits, got, tt.want)
		}
	}
}
