package math

import "math"

// Round rounds to n decimal places, with halves rounded away from zero.
func Round(f float64, n int) float64 {
	switch {
	case math.IsInf(f, 0) || math.IsNaN(f) || n > 323:
		return f
	case n < -308:
		return math.Copysign(0, f)
	case n < 0:
		scale := math.Pow10(-n)
		return math.Round(f/scale) * scale
	default:
		// Scale separately when 10^n itself is too large to represent.
		scale, extra := math.Pow10(min(n, 308)), math.Pow10(max(0, n-308))
		scaled := (f * scale) * extra
		if math.IsInf(scaled, 0) {
			return f
		}
		return (math.Round(scaled) / extra) / scale
	}
}

const MaxUint = ^uint(0)
const MinUint = 0
const MaxInt = int(MaxUint >> 1)
const MinInt = -MaxInt - 1

func MinInts(a int, vals ...int) int {
	min := a
	for _, v := range vals {
		if v < min {
			min = v
		}
	}
	return min
}

func MaxInts(a int, vals ...int) int {
	max := a
	for _, v := range vals {
		if v > max {
			max = v
		}
	}
	return max
}
