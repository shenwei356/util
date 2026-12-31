package stats

import (
	"math"
	"math/rand"
	"testing"
)

type testCase struct {
	data []float64

	q1, median, q3 float64
	min, max       float64
}

var cases = []testCase{
	{
		data:   []float64{},
		median: 0,
		q1:     0,
		q3:     0,
		min:    0,
		max:    0,
	},
	{
		data:   []float64{2},
		median: 2,
		q1:     2,
		q3:     2,
		min:    2,
		max:    2,
	},
	{
		data:   []float64{1, 2},
		median: 1.5,
		q1:     1,
		q3:     2,
		min:    1,
		max:    2,
	},
	{
		data:   []float64{1, 2, 3},
		median: 2,
		q1:     1.5,
		q3:     2.5,
		min:    1,
		max:    3,
	},
	{
		data:   []float64{1, 2, 3, 4},
		median: 2.5,
		q1:     1.5,
		q3:     3.5,
		min:    1,
		max:    4,
	},
	{
		data:   []float64{2, 3, 4, 5, 6, 7, 8, 9},
		median: 5.5,
		q1:     3.5,
		q3:     7.5,
		min:    2,
		max:    9,
	},
	{
		data:   []float64{0.5, 0.6, 0.7, 0.8, 0.8, 0.85, 0.9},
		median: 0.8,
		q1:     0.65,
		q3:     0.825,
		min:    0.5,
		max:    0.9,
	},
	{
		data:   []float64{1, 0.8, 0.8, 0.85, 0.9},
		median: 0.85,
		q1:     0.8,
		q3:     0.9,
		min:    0.8,
		max:    1,
	},
}

func Test(t *testing.T) {
	stats := NewQuantiler()

	for i, _case := range cases {
		rand.Shuffle(len(_case.data), func(i, j int) {
			_case.data[i], _case.data[j] = _case.data[j], _case.data[i]
		})

		stats.Reset()

		for _, l := range _case.data {
			stats.Add(l)
		}
		if stats.Count() != uint64(len(_case.data)) {
			t.Errorf("case %d: count mismatch", i)
		}

		min := stats.Min()
		if min != _case.min {
			t.Errorf("case %d: min mismatch: %f != %f", i, min, _case.min)
		}

		max := stats.Max()
		if max != _case.max {
			t.Errorf("case %d: max mismatch: %f != %f", i, max, _case.max)
		}

		median := stats.Median()
		if math.Abs(median-_case.median) > 0.001 {
			t.Errorf("case %d: median mismatch: %f != %f", i, median, _case.median)
		}

		q1 := stats.Q1()
		if math.Abs(q1-_case.q1) > 0.001 {
			t.Errorf("case %d: q1 mismatch: %f != %f", i, q1, _case.q1)
		}

		q3 := stats.Q3()
		if math.Abs(q3-_case.q3) > 0.001 {
			t.Errorf("case %d: q3 mismatch: %f != %f", i, q3, _case.q3)
		}

	}
}

func TestQuantilerP90(t *testing.T) {
	cases := []struct {
		data []float64
		want float64
	}{
		{nil, 0},
		{[]float64{0.8}, 0.8},
		{[]float64{2, 1}, 1.5},
		{[]float64{3, 1, 2}, 2.5},
		{[]float64{1, 2, 3, 3, 4, 5, 6, 7, 5}, 6.5},
		{[]float64{0, 1, 1, 2, 3, 3, 3, 4, 5, 6, 7, 4, 2, 1, 4, 5, 6, 6, 4, 2, 2, 4, 10}, 6},
	}
	q := NewQuantiler()
	for _, tc := range cases {
		q.Reset()
		for _, value := range tc.data {
			q.Add(value)
		}
		if got := q.Percentile(90); got != tc.want {
			t.Errorf("P90 of %v = %g, want %g", tc.data, got, tc.want)
		}
	}
}

func TestQuantilerExtremaAndMedianLimits(t *testing.T) {
	q := NewQuantiler()
	q.Add(-5)
	q.Add(-2)
	if got := q.Max(); got != -2 {
		t.Errorf("max = %v, want -2", got)
	}
	q.Reset()
	q.Add(math.NaN())
	q.Add(-2)
	q.Add(math.NaN())
	if q.Min() != -2 || q.Max() != -2 {
		t.Errorf("extrema around NaN = %v, %v; want both -2", q.Min(), q.Max())
	}
	q.Reset()
	q.Add(math.Inf(1))
	if !math.IsInf(q.Min(), 1) {
		t.Errorf("min = %v, want +Inf", q.Min())
	}
	q.Reset()
	q.Add(math.MaxFloat64 / 2)
	q.Add(math.MaxFloat64)
	if got := q.Median(); got != math.MaxFloat64*0.75 {
		t.Errorf("median = %v, want %v", got, math.MaxFloat64*0.75)
	}
}

func TestQuantilerPercentileNearRank(t *testing.T) {
	q := NewQuantiler()
	q.Add(10)
	q.Add(20)
	for p, want := range map[float64]float64{25: 10, 50: 10, 50.01: 15, 100: 20} {
		if got := q.Percentile(p); got != want {
			t.Errorf("percentile %v = %v, want %v", p, got, want)
		}
	}
}

func TestQuantilerNaN(t *testing.T) {
	q := NewQuantiler()
	for _, v := range []float64{1, 2, math.NaN(), 3, 4} {
		q.Add(v)
	}
	for _, got := range []float64{q.Q1(), q.Median(), q.Q3(), q.Percentile(100), q.Mean()} {
		if !math.IsNaN(got) {
			t.Fatalf("statistic = %g, want NaN", got)
		}
	}
	if q.Count() != 5 || q.Min() != 1 || q.Max() != 4 {
		t.Fatalf("count/min/max = %d/%g/%g", q.Count(), q.Min(), q.Max())
	}
	q.Reset()
	q.Add(2)
	if q.Median() != 2 {
		t.Fatalf("median after Reset = %g", q.Median())
	}
}

func TestMeanWithOverflowingSum(t *testing.T) {
	q := NewQuantiler()
	q.Add(math.MaxFloat64)
	q.Add(math.MaxFloat64)
	if got := q.Mean(); got != math.MaxFloat64 {
		t.Fatalf("mean = %g, want %g", got, math.MaxFloat64)
	}
	q.Add(-math.MaxFloat64)
	if got := q.Mean(); got != math.MaxFloat64/3 {
		t.Fatalf("mean = %g, want %g", got, math.MaxFloat64/3)
	}
	q.Add(-math.MaxFloat64)
	if got := q.Mean(); got != 0 {
		t.Fatalf("mean after cancellation = %g, want 0", got)
	}
	q.Add(math.Inf(-1))
	if got := q.Mean(); !math.IsInf(got, -1) {
		t.Fatalf("mean after -Inf = %g", got)
	}
	q.Reset()
	q.Add(9)
	if q.Mean() != 9 {
		t.Fatalf("mean after Reset = %g", q.Mean())
	}
}

func TestQuantilerSumAndMean(t *testing.T) {
	m, inf, nan := math.MaxFloat64, math.Inf(1), math.NaN()
	tiny := math.SmallestNonzeroFloat64
	q := NewQuantiler()
	for _, tc := range []struct {
		name      string
		data      []float64
		sum, mean float64
	}{
		{"overflow then infinity", []float64{m, m, -inf}, -inf, -inf},
		{"infinity first", []float64{-inf, m, m}, -inf, -inf},
		{"finite overflow", []float64{m, m}, inf, m},
		{"overflow then cancellation", []float64{m, m, -m, -m}, 0, 0},
		{"lost low bit", []float64{1e16, 1, -1e16}, 1, 1.0 / 3},
		{"subnormal retained", []float64{1, -tiny, -1}, -tiny, math.Copysign(0, -1)},
		{"opposite infinities", []float64{inf, -inf}, nan, nan},
		{"NaN with infinity", []float64{inf, nan}, nan, nan},
		{"empty", nil, 0, nan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q.Reset()
			for _, v := range tc.data {
				q.Add(v)
			}
			for _, check := range []struct {
				name      string
				got, want float64
			}{
				{"Sum", q.Sum(), tc.sum},
				{"Mean", q.Mean(), tc.mean},
			} {
				if math.IsNaN(check.want) && math.IsNaN(check.got) {
					continue
				}
				if math.Float64bits(check.got) != math.Float64bits(check.want) {
					t.Errorf("%s() = %g, want %g", check.name, check.got, check.want)
				}
			}
		})
	}
}
