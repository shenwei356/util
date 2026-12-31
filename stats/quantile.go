package stats

import (
	"math"
	"math/big"

	"github.com/twotwotwo/sorts"
)

type valueCount struct {
	Value, Count float64
}

type valueCounts []valueCount

func (c valueCounts) Len() int           { return len(c) }
func (c valueCounts) Less(i, j int) bool { return c[i].Value < c[j].Value }
func (c valueCounts) Swap(i, j int)      { c[i], c[j] = c[j], c[i] }

// finiteSumShift scales every finite float64 to an integer, including subnormals.
const finiteSumShift = 1074

type Quantiler struct {
	count map[float64]float64 // value -> count

	n         uint64
	min, max  float64
	hasNaN    bool
	infinite  float64 // The sum of explicit infinities, independent of finite values.
	finiteSum big.Int // Exact sum in units of the smallest positive float64.
	sumTerm   big.Int // Scratch space reused for each finite observation.

	// for sorting
	counts    []valueCount // value, count
	accCounts []valueCount // value, accumulative count
	sorted    bool
}

// NewQuantiler initializes a Quantiler
func NewQuantiler() *Quantiler {
	return &Quantiler{
		count:     make(map[float64]float64, 1024),
		counts:    make([]valueCount, 0, 1024),
		accCounts: make([]valueCount, 0, 1024),
	}
}

// Reset clears all data so the Quantiler can be reused.
func (stats *Quantiler) Reset() {
	clear(stats.count)
	// for k := range stats.count {
	// 	delete(stats.count, k)
	// }
	stats.n = 0
	stats.min = 0
	stats.max = 0
	stats.hasNaN = false
	stats.infinite = 0
	stats.finiteSum.SetInt64(0)
	stats.counts = stats.counts[:0]
	stats.accCounts = stats.accCounts[:0]
	stats.sorted = false
}

// Add adds one observation. NaN counts as an observation and propagates to the
// sum, mean and quantiles. Min and Max skip NaN if another value is present.
func (stats *Quantiler) Add(value float64) {
	stats.n++

	if stats.n == 1 || math.IsNaN(stats.max) || value > stats.max {
		stats.max = value
	}
	if stats.n == 1 || math.IsNaN(stats.min) || value < stats.min {
		stats.min = value
	}

	if math.IsNaN(value) {
		stats.hasNaN = true
		return
	}
	if math.IsInf(value, 0) {
		stats.infinite += value
	} else if value != 0 && !stats.hasNaN && stats.infinite == 0 {
		stats.addFinite(value)
	}
	stats.count[value]++
	stats.sorted = false
}

// addFinite accumulates the binary significand at its exact position.
func (stats *Quantiler) addFinite(value float64) {
	bits := math.Float64bits(value)
	exponent := uint(bits>>52) & 0x7ff
	significand := bits & ((1 << 52) - 1)
	if exponent != 0 {
		// Normal values have an implicit leading bit. Subnormals are unshifted.
		significand |= 1 << 52
		exponent--
	}
	stats.sumTerm.SetUint64(significand)
	stats.sumTerm.Lsh(&stats.sumTerm, exponent)
	if bits>>63 != 0 {
		stats.finiteSum.Sub(&stats.finiteSum, &stats.sumTerm)
	} else {
		stats.finiteSum.Add(&stats.finiteSum, &stats.sumTerm)
	}
}

func (stats *Quantiler) sort() {
	stats.counts = stats.counts[:0]
	for value, count := range stats.count {
		stats.counts = append(stats.counts, valueCount{value, count})
	}
	sorts.Quicksort(valueCounts(stats.counts))

	stats.accCounts = stats.accCounts[:0]
	for i, data := range stats.counts {
		if i == 0 {
			stats.accCounts = append(stats.accCounts, valueCount{data.Value, data.Count})
		} else {
			stats.accCounts = append(stats.accCounts, valueCount{data.Value, data.Count + stats.accCounts[i-1].Count})
		}
	}

	stats.sorted = true
}

// Count returns number of elements
func (stats *Quantiler) Count() uint64 {
	return stats.n
}

// Min returns the minimum value
func (stats *Quantiler) Min() float64 {
	if stats.n == 0 {
		return 0
	}
	return stats.min
}

// Max returns the maxinimum length
func (stats *Quantiler) Max() float64 {
	if stats.n == 0 {
		return 0
	}
	return stats.max
}

// Sum returns the sum, rounded to float64.
func (stats *Quantiler) Sum() float64 {
	return stats.scaledSum(1)
}

// Mean returns the arithmetic mean, or NaN if no values were added.
func (stats *Quantiler) Mean() float64 {
	if stats.n == 0 {
		return math.NaN()
	}
	return stats.scaledSum(stats.n)
}

// scaledSum divides before rounding so an overflowing sum can yield a finite mean.
func (stats *Quantiler) scaledSum(divisor uint64) float64 {
	if stats.hasNaN {
		return math.NaN()
	}
	if stats.infinite != 0 {
		return stats.infinite
	}
	if stats.finiteSum.Sign() == 0 {
		return 0
	}
	var denominator big.Int
	denominator.SetUint64(divisor)
	denominator.Lsh(&denominator, finiteSumShift)
	var result big.Rat
	result.SetFrac(&stats.finiteSum, &denominator)
	value, _ := result.Float64()
	return value
}

// Q2 returns Q2
func (stats *Quantiler) Q2() float64 {
	return stats.Median()
}

// Median returns median
func (stats *Quantiler) Median() float64 {
	if stats.hasNaN {
		return math.NaN()
	}
	if !stats.sorted {
		stats.sort()
	}
	if len(stats.counts) == 0 {
		return 0
	}

	if len(stats.counts) == 1 {
		return float64(stats.counts[0].Value)
	}

	even := stats.n&1 == 0        // %2 == 0
	var iMedianL, iMedianR uint64 // 0-based
	if even {
		iMedianL = uint64(stats.n/2) - 1 // 3
		iMedianR = uint64(stats.n / 2)   // 4
	} else {
		iMedianL = uint64(stats.n / 2)
	}

	return stats.getValue(even, iMedianL, iMedianR)
}

// Q1 returns Q1
func (stats *Quantiler) Q1() float64 {
	if stats.hasNaN {
		return math.NaN()
	}
	if !stats.sorted {
		stats.sort()
	}
	if len(stats.counts) == 0 {
		return 0
	}

	if len(stats.counts) == 1 {
		return stats.counts[0].Value
	}

	even := stats.n&1 == 0        // %2 == 0
	var iMedianL, iMedianR uint64 // 0-based
	var n uint64
	if even {
		n = stats.n / 2
	} else {
		n = (stats.n + 1) / 2
	}

	even = n%2 == 0
	if even {
		iMedianL = uint64(n/2) - 1
		iMedianR = uint64(n / 2)
	} else {
		iMedianL = uint64(n / 2)
	}

	return stats.getValue(even, iMedianL, iMedianR)
}

// Q3 returns Q3
func (stats *Quantiler) Q3() float64 {
	if stats.hasNaN {
		return math.NaN()
	}
	if !stats.sorted {
		stats.sort()
	}
	if len(stats.counts) == 0 {
		return 0
	}

	if len(stats.counts) == 1 {
		return stats.counts[0].Value
	}

	even := stats.n&1 == 0        // %2 == 0
	var iMedianL, iMedianR uint64 // 0-based
	var mean, n uint64
	if even {
		n = stats.n / 2
		mean = n
	} else {
		n = (stats.n + 1) / 2
		mean = stats.n / 2
	}

	even = n%2 == 0
	if even {
		iMedianL = uint64(n/2) - 1 + mean
		iMedianR = uint64(n/2) + mean
	} else {
		iMedianL = uint64(n/2) + mean
	}

	return stats.getValue(even, iMedianL, iMedianR)
}

func (stats *Quantiler) getValue(even bool, iMedianL uint64, iMedianR uint64) float64 {

	var accCount float64

	var flag bool
	var prev float64

	for _, data := range stats.accCounts {
		accCount = data.Count

		if flag {
			// the middle two having different value.
			// example: 1, 2, 3, 4 or 1, 2
			sum := data.Value + prev
			if math.IsInf(sum, 0) && !math.IsInf(data.Value, 0) && !math.IsInf(prev, 0) {
				// Halve finite values first only when their sum would overflow.
				return data.Value/2 + prev/2
			}
			return sum / 2
		}

		if accCount >= float64(iMedianL+1) {
			if even {
				if accCount >= float64(iMedianR+1) {
					// having >=2 of same value in the middle.
					// example: 2, 2, 2, 3, 3, 4, 8, 8
					return data.Value
				}
				flag = true
				prev = data.Value
			} else {
				// right here
				return data.Value
			}
		}
	}

	// never happen
	// panic("should never happen")
	return 0
}

func (stats *Quantiler) Percentile(percent float64) float64 {
	if !(percent > 0 && percent <= 100) {
		panic("invalid percentile")
	}
	if stats.hasNaN {
		return math.NaN()
	}
	if !stats.sorted {
		stats.sort()
	}
	if len(stats.counts) == 0 {
		return 0
	}

	if len(stats.counts) == 1 {
		return float64(stats.counts[0].Value)
	}

	rank := float64(stats.n) * percent / 100
	if rank < 1 {
		return stats.counts[0].Value
	}
	lower := uint64(rank)
	return stats.getValue(rank != float64(lower), lower-1, lower)
}
