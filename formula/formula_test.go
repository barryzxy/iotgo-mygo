package formula

import (
	"strconv"
	"testing"
)

// grid is a tiny Sheet backed by a map.
type grid map[string]float64

func (g grid) Cell(ref string) (float64, bool) {
	v, ok := g[ref]
	return v, ok
}

// Range expands an A1:B2 span over the map, skipping gaps.
func (g grid) Range(from, to string) []float64 {
	c0, r0 := split(from)
	c1, r1 := split(to)
	var out []float64
	for c := c0; c <= c1; c++ {
		for r := r0; r <= r1; r++ {
			if v, ok := g[colName(c)+strconv.Itoa(r)]; ok {
				out = append(out, v)
			}
		}
	}
	return out
}

// split turns A1 into a column index and row.
func split(ref string) (int, int) {
	i := 0
	for i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z' {
		i++
	}
	col := 0
	for _, c := range ref[:i] {
		col = col*26 + int(c-'A') + 1
	}
	row, _ := strconv.Atoi(ref[i:])
	return col, row
}

// colName turns a 1-based column index back into letters.
func colName(col int) string {
	var b []byte
	for col > 0 {
		col--
		b = append([]byte{byte('A' + col%26)}, b...)
		col /= 26
	}
	return string(b)
}

func TestArithmetic(t *testing.T) {
	cases := []struct {
		expr string
		want float64
	}{
		{"1+2*3", 7},
		{"(1+2)*3", 9},
		{"2^3^2", 512}, // power is right associative
		{"-2+5", 3},
		{"10%3", 1},
		{"7/2", 3.5},
		{"100/4/5", 5},
	}
	for _, tc := range cases {
		got, err := Eval(tc.expr, grid{})
		if err != nil || got != tc.want {
			t.Errorf("Eval(%q) = %v, %v; want %v", tc.expr, got, err, tc.want)
		}
	}
}

func TestRefsAndRanges(t *testing.T) {
	g := grid{"A1": 2, "A2": 3, "B1": 4, "B2": 5}
	cases := []struct {
		expr string
		want float64
	}{
		{"A1+B2", 7},
		{"SUM(A1:A2)", 5},
		{"SUM(A1:B2)", 14},
		{"AVERAGE(A1:B2)", 3.5},
		{"MIN(A1:B2)", 2},
		{"MAX(A1:B2)", 5},
		{"COUNT(A1:B2)", 4},
		{"PRODUCT(A1:A2)", 6},
	}
	for _, tc := range cases {
		got, err := Eval(tc.expr, g)
		if err != nil || got != tc.want {
			t.Errorf("Eval(%q) = %v, %v; want %v", tc.expr, got, err, tc.want)
		}
	}
}

func TestSingleFunctions(t *testing.T) {
	if v, _ := Eval("ABS(-9)", grid{}); v != 9 {
		t.Errorf("ABS = %v want 9", v)
	}
	if v, _ := Eval("ROUND(3.14159, 2)", grid{}); v != 3.14 {
		t.Errorf("ROUND = %v want 3.14", v)
	}
	if v, _ := Eval("ROUND(2.5)", grid{}); v != 3 {
		t.Errorf("ROUND half up = %v want 3", v)
	}
}

func TestErrors(t *testing.T) {
	bad := []string{"1/0", "SUM(", "FOO(1)", "1 2", "A1", "1+"}
	for _, expr := range bad {
		if _, err := Eval(expr, grid{}); err == nil {
			t.Errorf("Eval(%q) should fail", expr)
		}
	}
}

// A range spanning empty cells keeps only present values.
func TestRangeSkipsGaps(t *testing.T) {
	g := grid{"A1": 1, "A3": 3}
	if v, _ := Eval("SUM(A1:A3)", g); v != 4 {
		t.Errorf("SUM over gap = %v want 4", v)
	}
}
