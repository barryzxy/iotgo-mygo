package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// The dense net is what a printed chart is busy with: between the rings it
// names it carries the ones a measurement is read from, thickening the
// graduation as the curves crowd the edge of the disk. vue tabulates them,
// group by group, each group cut back to the disk by a mask standing on one
// ring of the other family. Those masks cannot be reproduced as a rule, and
// they do not need to be: what the tabling says is a ladder of values, which
// is what is kept here.

// band is one rung of a dense ladder: the values from, up to and including to,
// every step.
type band struct {
	from, to, step float64
}

// rungs are the values a set of rungs tables, in order and without the
// rounding a repeated addition of a binary fraction leaves behind. Where two
// rungs meet, one value is kept.
func rungs(bands []band) []float64 {
	var out []float64
	for _, b := range bands {
		for i := 0; ; i++ {
			v := math.Round((b.from+float64(i)*b.step)*100) / 100
			if v > b.to {
				break
			}
			if n := len(out); n > 0 && out[n-1] == v {
				continue
			}
			out = append(out, v)
		}
	}
	return out
}

// FineResistance is the resistance ladder the dense net is drawn for: hundredths
// of a resistance where the rings crowd the short circuit, twentieths between
// there and the matched point, and coarser still the further out they run,
// which is how far apart they are then. It is vue-smith-chart's thin layer
// gathered to one step per band, and it carries every value that page tables.
func FineResistance() []float64 {
	return rungs([]band{
		{0.01, 0.05, 0.01},
		{0.05, 1, 0.05},
		{1, 2, 0.1},
		{2, 5, 0.5},
		{5, 10, 1},
		{10, 20, 2},
		{20, 50, 10},
	})
}

// FineReactance is the same ladder for the arcs, one for each side of the axis.
// It stops where the arcs are close enough to the axis to be mistaken for it:
// a reactance of fifty is drawn as the edge of the chart and the open circuit,
// and no measurement is read off it.
func FineReactance() []float64 {
	pos := rungs([]band{
		{0.05, 1, 0.05},
		{1, 2, 0.1},
		{2, 5, 0.5},
		{5, 10, 1},
		{10, 20, 5},
	})
	out := make([]float64, 0, 2*len(pos))
	for i := len(pos) - 1; i >= 0; i-- {
		out = append(out, -pos[i])
	}
	return append(out, pos...)
}

// paintFine strokes the dense net under the grid the chart is named for, in a
// paler line, so that the rings a caller reads values off are the ones left
// standing out.
//
// The whole face is the only clip it asks for. A band between two resistance
// circles would be the obvious thing to cut each rung to, and it is wrong:
// those circles are not nested by how far they reflect. Every one of them
// reaches the open circuit at the disk's right edge, and the ones below the
// matched point hold the centre inside them, so a ring cut between two of the
// named ones would be erased rather than trimmed. vue gets away with it
// because its masks are hand-picked per group, which is the part of its thin
// layer that does not carry over.
//
// A chart asked to thin its ladders is the rule that carries over instead, and
// is applied here rather than by picking groups by hand: the dense net is where
// the crowding at the two ends of the axis is worst, being tabled in hundredths
// toward them.
func (ch *chart) paintFine(p *ui.Painter, pal Palette, d disk) {
	if !ch.props.Labels.FineGrid {
		return
	}
	face := &ui.Path{}
	circle(face, d, Circle{R: 1})
	p.ClipPath(face, func() {
		rungs, arcs := FineResistance(), FineReactance()
		if ch.props.Grid.Thin {
			gap := figureGap(pal)
			rungs, arcs = thinResistance(rungs, d.R, gap), thinReactance(arcs, d.R, gap)
		}
		path := &ui.Path{}
		for _, v := range rungs {
			if c, ok := ResistanceRing(v); ok {
				circle(path, d, c)
			}
		}
		for _, v := range arcs {
			if a, ok := ReactanceRing(v); ok {
				arc(path, d, a)
			}
		}
		p.StrokePath(path, max(pal.FineWidth, 0.5), pal.Fine)
	})
}
