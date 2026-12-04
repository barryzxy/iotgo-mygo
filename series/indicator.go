package series

import "math"

// Bollinger returns mid, upper and lower bands k widths apart.
func Bollinger(vs []float64, period int, k float64) (mid, upper, lower []float64) {
	mid = SMA(vs, period)
	upper, lower = nan(len(vs)), nan(len(vs))
	for i := range vs {
		if math.IsNaN(mid[i]) {
			continue
		}
		sd := stdev(vs, i, period)
		upper[i] = mid[i] + k*sd
		lower[i] = mid[i] - k*sd
	}
	return
}

// stdev is the population standard deviation of the window.
func stdev(vs []float64, i, period int) float64 {
	m := window(vs, i, period)
	if math.IsNaN(m) {
		return math.NaN()
	}
	sum := 0.0
	for j := i - period + 1; j <= i; j++ {
		d := vs[j] - m
		sum += d * d
	}
	return math.Sqrt(sum / float64(period))
}

// MACD returns the line, signal line and histogram.
func MACD(vs []float64, fast, slow, signal int) (line, sig, hist []float64) {
	check(fast)
	check(slow)
	check(signal)
	if fast >= slow {
		panic("series: MACD fast period must stay below slow")
	}
	ef, es := EMA(vs, fast), EMA(vs, slow)
	line = nan(len(vs))
	for i := range vs {
		if !math.IsNaN(ef[i]) && !math.IsNaN(es[i]) {
			line[i] = ef[i] - es[i]
		}
	}
	sig = EMA(line, signal)
	hist = nan(len(vs))
	for i := range vs {
		if !math.IsNaN(line[i]) && !math.IsNaN(sig[i]) {
			hist[i] = line[i] - sig[i]
		}
	}
	return
}

// RSI returns the relative strength index over period points.
func RSI(vs []float64, period int) []float64 {
	check(period)
	out := nan(len(vs))
	if len(vs) <= period {
		return out
	}
	gain, loss := 0.0, 0.0
	for i := 1; i <= period; i++ {
		if d := vs[i] - vs[i-1]; d > 0 {
			gain += d
		} else {
			loss -= d
		}
	}
	gain, loss = gain/float64(period), loss/float64(period)
	out[period] = rsi(gain, loss)
	for i := period + 1; i < len(vs); i++ {
		g, l := 0.0, 0.0
		if d := vs[i] - vs[i-1]; d > 0 {
			g = d
		} else {
			l = -d
		}
		gain = (gain*float64(period-1) + g) / float64(period)
		loss = (loss*float64(period-1) + l) / float64(period)
		out[i] = rsi(gain, loss)
	}
	return out
}

// rsi maps average gain and loss to 0 to 100.
func rsi(gain, loss float64) float64 {
	switch {
	case loss == 0 && gain == 0:
		return 50
	case loss == 0:
		return 100
	}
	rs := gain / loss
	return 100 - 100/(1+rs)
}

// KDJ returns K, D, J lines from candles.
func KDJ(high, low, cl []float64, n, kp, dp int) (k, d, j []float64) {
	if len(high) != len(low) || len(low) != len(cl) {
		panic("series: KDJ needs equal lengths")
	}
	check(n)
	check(kp)
	check(dp)
	k, d, j = nan(len(cl)), nan(len(cl)), nan(len(cl))
	ck, cd := 50.0, 50.0
	for i := range cl {
		if !valid(i, n) {
			continue
		}
		ll, hh := math.Inf(1), math.Inf(-1)
		for a := i - n + 1; a <= i; a++ {
			ll = min(ll, low[a])
			hh = max(hh, high[a])
		}
		rsv := 0.0
		if hh > ll {
			rsv = (cl[i] - ll) / (hh - ll) * 100
		}
		ck = (ck*float64(kp-1) + rsv) / float64(kp)
		cd = (cd*float64(dp-1) + ck) / float64(dp)
		k[i], d[i], j[i] = ck, cd, 3*ck-2*cd
	}
	return
}
