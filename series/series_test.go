package series

import (
	"math"
	"testing"
)

// approx reports whether a and b are near equal.
func approx(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

// SMA averages trailing points and warms up with NaN.
func TestSMA(t *testing.T) {
	got := SMA([]float64{1, 2, 3, 4, 5}, 3)
	same(t, "SMA", got, []float64{math.NaN(), math.NaN(), 2, 3, 4})
}

// EMA seeds with SMA then smooths exponentially.
func TestEMA(t *testing.T) {
	got := EMA([]float64{1, 2, 3, 4}, 3)
	same(t, "EMA", got, []float64{math.NaN(), math.NaN(), 2, 3})
}

// Bollinger sits k standard deviations from the mean.
func TestBollinger(t *testing.T) {
	mid, up, lo := Bollinger([]float64{1, 2, 3, 4, 5}, 3, 2)
	if !approx(mid[2], 2) || !approx(up[2], 3.6329931618554523) || !approx(lo[2], 0.3670068381445477) {
		t.Errorf("Bollinger window 1,2,3: mid %v up %v lo %v", mid[2], up[2], lo[2])
	}
	if !math.IsNaN(up[1]) {
		t.Error("Bollinger band defined before warmup")
	}
}

// MACD histogram equals line minus its signal.
func TestMACD(t *testing.T) {
	vs := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	line, sig, hist := MACD(vs, 3, 5, 3)
	for i := range vs {
		if math.IsNaN(line[i]) || math.IsNaN(sig[i]) {
			continue
		}
		if !approx(hist[i], line[i]-sig[i]) {
			t.Fatalf("MACD hist[%d] = %v, want %v", i, hist[i], line[i]-sig[i])
		}
	}
	if !math.IsNaN(line[0]) {
		t.Error("MACD line defined before warmup")
	}
}

// RSI reaches 100 on rises and 0 on falls.
func TestRSI(t *testing.T) {
	up := RSI([]float64{1, 2, 3, 4, 5, 6, 7}, 5)
	down := RSI([]float64{7, 6, 5, 4, 3, 2, 1}, 5)
	if !approx(up[5], 100) || !approx(down[5], 0) {
		t.Errorf("RSI up %v down %v", up[5], down[5])
	}
	if !math.IsNaN(up[4]) {
		t.Error("RSI defined before warmup")
	}
}

// KDJ keeps J at three K minus two D.
func TestKDJ(t *testing.T) {
	h := []float64{1, 2, 3, 4, 5}
	k, d, j := KDJ(h, h, h, 3, 3, 3)
	if !math.IsNaN(k[1]) || math.IsNaN(k[2]) {
		t.Fatal("KDJ warmup wrong")
	}
	for i := 2; i < len(h); i++ {
		if !approx(j[i], 3*k[i]-2*d[i]) {
			t.Errorf("KDJ J[%d] = %v, want %v", i, j[i], 3*k[i]-2*d[i])
		}
	}
}

// same compares a result, treating NaN slots as equal.
func same(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s length %d, want %d", name, len(got), len(want))
	}
	for i := range want {
		if math.IsNaN(want[i]) {
			if !math.IsNaN(got[i]) {
				t.Errorf("%s[%d] = %v, want NaN", name, i, got[i])
			}
			continue
		}
		if !approx(got[i], want[i]) {
			t.Errorf("%s[%d] = %v, want %v", name, i, got[i], want[i])
		}
	}
}
