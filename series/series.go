// Package series computes technical indicators over number sequences.
package series

import "math"

// SMA returns the simple moving average over period points.
func SMA(vs []float64, period int) []float64 {
	check(period)
	out := nan(len(vs))
	for i := range vs {
		out[i] = window(vs, i, period)
	}
	return out
}

// EMA returns the exponential moving average over period points.
func EMA(vs []float64, period int) []float64 {
	check(period)
	out := nan(len(vs))
	alpha := 2 / float64(period+1)
	seed, prev := false, 0.0
	for i, v := range vs {
		if math.IsNaN(v) {
			continue
		}
		if !seed {
			m := window(vs, i, period)
			if math.IsNaN(m) {
				continue
			}
			out[i], prev, seed = m, m, true
			continue
		}
		prev = alpha*v + (1-alpha)*prev
		out[i] = prev
	}
	return out
}

// check panics unless period is at least one.
func check(period int) {
	if period < 1 {
		panic("series: period must be at least 1")
	}
}

// nan returns n values, each NaN.
func nan(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

// valid reports whether i has period samples behind it.
func valid(i, period int) bool {
	return i >= period-1
}

// window is the mean of the trailing period points.
func window(vs []float64, i, period int) float64 {
	if !valid(i, period) {
		return math.NaN()
	}
	sum := 0.0
	for j := i - period + 1; j <= i; j++ {
		if math.IsNaN(vs[j]) {
			return math.NaN()
		}
		sum += vs[j]
	}
	return sum / float64(period)
}
