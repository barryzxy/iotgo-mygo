package data

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/formula"
)

// gridSheet adapts a cell grid to the formula engine.
type gridSheet struct {
	cells [][]string
	seen  map[string]bool
}

// Cell resolves one reference, following nested formulas.
func (s gridSheet) Cell(ref string) (float64, bool) {
	r, col, ok := splitRef(ref)
	if !ok || r >= len(s.cells) || col >= len(s.cells[0]) {
		return 0, false
	}
	raw := s.cells[r][col]
	if strings.HasPrefix(raw, "=") {
		if s.seen[ref] {
			return 0, false
		}
		s.seen[ref] = true
		v, err := formula.Eval(raw[1:], s)
		delete(s.seen, ref)
		if err != nil {
			return 0, false
		}
		return v, true
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// Range expands a rectangular span into its numeric cells.
func (s gridSheet) Range(from, to string) []float64 {
	r0, c0, ok1 := splitRef(from)
	r1, c1, ok2 := splitRef(to)
	if !ok1 || !ok2 {
		return nil
	}
	if r0 > r1 {
		r0, r1 = r1, r0
	}
	if c0 > c1 {
		c0, c1 = c1, c0
	}
	var out []float64
	for r := r0; r <= r1 && r < len(s.cells); r++ {
		for c := c0; c <= c1 && c < len(s.cells[r]); c++ {
			if v, ok := s.Cell(refOf(c, r)); ok {
				out = append(out, v)
			}
		}
	}
	return out
}

// displayText renders a cell, evaluating formula text.
func displayText(cells [][]string, r, col int) string {
	raw := cells[r][col]
	if !strings.HasPrefix(raw, "=") {
		return raw
	}
	s := gridSheet{cells: cells, seen: map[string]bool{refOf(col, r): true}}
	v, err := formula.Eval(raw[1:], s)
	if err != nil {
		return "#ERR"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// refOf names a cell like letters plus a one-based row.
func refOf(col, row int) string { return letters(col) + strconv.Itoa(row+1) }

// splitRef turns A1 back into a zero-based row and column.
func splitRef(ref string) (row, col int, ok bool) {
	i := 0
	for i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z' {
		col = col*26 + int(ref[i]-'A') + 1
		i++
	}
	if i == 0 || i == len(ref) {
		return 0, 0, false
	}
	n, err := strconv.Atoi(ref[i:])
	if err != nil || n < 1 {
		return 0, 0, false
	}
	return n - 1, col - 1, true
}
