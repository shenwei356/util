package math

import (
	"math"
	"math/big"
)

// Round rounds the float64 value to n decimal places, with halves rounded
// away from zero. The rounded decimal value is returned as a float64.
func Round(f float64, n int) float64 {
	switch {
	case math.IsInf(f, 0) || math.IsNaN(f) || n > 323 || f == 0:
		return f
	case n < -308:
		return math.Copysign(0, f)
	case n == 0:
		return math.Round(f)
	case n > 0 && math.Trunc(f) == f:
		return f
	}

	// Powers through 10^22 are exactly representable. Below 2^52 the
	// scaled float can represent half-integers, so only a rounded tie
	// needs an exact residual to locate the input relative to the tie.
	magnitude := math.Abs(f)
	if places := max(n, -n); places <= 22 {
		scale := math.Pow10(places)
		scaled := magnitude * scale
		if n < 0 {
			scaled = magnitude / scale
		}
		if scaled < 1<<52 {
			whole := math.Round(scaled)
			if whole-scaled == 0.5 {
				var residual float64
				if n > 0 {
					residual = math.FMA(magnitude, scale, -scaled)
				} else {
					residual = math.FMA(-scaled, scale, magnitude)
				}
				if residual < 0 {
					whole--
				}
			}
			if n < 0 {
				return math.Copysign(whole*scale, f)
			}
			return math.Copysign(whole/scale, f)
		}
	}

	// Scale the exact binary value so rounding is not affected by an
	// intermediate float64 product or division.
	var value, scale big.Rat
	value.SetFloat64(magnitude)
	scale.SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(n, -n))), nil))
	if n > 0 {
		value.Mul(&value, &scale)
	} else {
		value.Quo(&value, &scale)
	}
	var whole, remainder big.Int
	whole.QuoRem(value.Num(), value.Denom(), &remainder)
	if remainder.Lsh(&remainder, 1).Cmp(value.Denom()) >= 0 {
		whole.Add(&whole, big.NewInt(1))
	}
	value.SetInt(&whole)
	if n > 0 {
		value.Quo(&value, &scale)
	} else {
		value.Mul(&value, &scale)
	}
	result, _ := value.Float64()
	return math.Copysign(result, f)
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
