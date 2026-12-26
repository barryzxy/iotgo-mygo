package chart

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// spread is the height ink k covers down column x.
func spread(tt *ui.Tester, x int, r ui.Rect, k s.Color) int {
	img := tt.Image()
	top, bot := -1, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		if p := img.RGBAAt(x, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
			if top < 0 {
				top = y
			}
			bot = y
		}
	}
	return bot - top
}

// rides checks a mark sits on the line rather than hanging off it: the ink
// the
// column carries is at most a dot tall, plus the line's stroke. Values cannot be
// swapped under a chart to watch it spring any more, since the view runs once
// and
// hands the chart a copy, so this is the part that can still break.
func rides(t *testing.T, tt *ui.Tester, x int, plot ui.Rect, ink s.Color, dot float32) {
	t.Helper()
	most := int(dot) + 6
	if n := spread(tt, x, plot, ink); n < 0 || n > most {
		t.Fatalf("ink spans %d px, want the mark on the line (0-%d)", n, most)
	}
}

func TestComboDotsRideLine(t *testing.T) {
	line := []float64{0, 5, 10}
	at := -1
	var ink s.Color
	var dot float32
	tt := uitest.Open(t, func() {
		c := ui.Current()
		ink, dot = tone(ui.Untrack(c.Theme), 1), ui.Untrack(c.Theme).Space(3)
		Combo("x", months, Series{Name: "Bars", Values: []float64{1, 1, 10}}, Series{Name: "Line", Values: line}, &at, ComboOptions{})
	}, 500, 340)
	settles(t, tt, "chart")
	bar := find(t, tt, "Feb: Bars 1, Line 5")
	rides(t, tt, int(bar.X+bar.W/2), find(t, tt, "x"), ink, dot)
}

func TestRangeBandRingRidesLine(t *testing.T) {
	mid, lo, hi := []float64{1, 5, 10}, []float64{0, 4, 9}, []float64{2, 6, 11}
	at := 1
	var ink s.Color
	var dot float32
	tt := uitest.Open(t, func() {
		c := ui.Current()
		// The band is painted with s.Palette.Accent, a token the theme fills in
		// as it draws: the tester's image holds the theme's color, not the token.
		ink, dot = ui.Untrack(c.Theme).Accent, ui.Untrack(c.Theme).Space(3)
		RangeBand("x", months, mid, lo, hi, &at, RangeBandOptions{})
	}, 500, 340)
	settles(t, tt, "chart")
	feb := find(t, tt, "Feb")
	rides(t, tt, int(feb.X+feb.W/2), find(t, tt, "x"), ink, dot)
}

func TestThresholdPointsRideLine(t *testing.T) {
	vs := []float64{0, 5, 10}
	at := -1
	var ink s.Color
	var dot float32
	tt := uitest.Open(t, func() {
		c := ui.Current()
		ink, dot = tone(ui.Untrack(c.Theme), 0), ui.Untrack(c.Theme).Space(3)
		Threshold("x", months, vs, 8, &at, ThresholdOptions{})
	}, 500, 340)
	settles(t, tt, "chart")
	feb := find(t, tt, "Feb")
	rides(t, tt, int(feb.X+feb.W/2), find(t, tt, "x"), ink, dot)
}

func TestTreeLinksMeetBoxes(t *testing.T) {
	kids := []Node{{Name: "b", Value: 1}, {Name: "c", Value: 1}}
	at := -1
	var ink s.Color
	tt := uitest.Open(t, func() {
		c := ui.Current()
		ink = ui.Untrack(c.Theme).Border
		TreeDiagram("x", []Node{{Name: "a", Children: kids}}, &at, TreeDiagramOptions{})
	}, 500, 340)
	settles(t, tt, "chart")
	b := find(t, tt, "b")
	p := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y)-2)
	if !(near(p.R, ink.R) && near(p.G, ink.G) && near(p.B, ink.B)) {
		t.Fatalf("no link just above box b (pixel %v, link %v)", p, ink)
	}
}
