package smithchart

import (
	"testing"
)

// A dense ladder numbers far more rings than the axis has room for. The
// figures that would land on one already written are left out, so that what a
// person reads is a row of numbers with gaps in it rather than a bar of ink -
// and every curve of the ladder is still drawn, since a ring can be read off
// the two it stands between.
func TestCrowdedFiguresGiveWayToThoseLaidFirst(t *testing.T) {
	crowded := disk{CX: 160, CY: 160, R: 160}
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		gap := figureGap(pal)
		want := netSlots(crowded, pal, FineResistance(), FineReactance(), true, true)
		if len(want) < 40 {
			t.Fatalf("the dense ladder lays out %d figures, want a printed chart's crowding", len(want))
		}
		var laid []slot
		for _, s := range want {
			if hasRoom(laid, s, gap) {
				laid = append(laid, s)
			}
		}
		if len(laid) == 0 || len(laid) >= len(want) {
			t.Errorf("a disk of 160 kept %d of the dense ladder's %d figures, want some room and some not",
				len(laid), len(want))
		}
		// What was kept really does not stand on a neighbour. The room is asked
		// for the very way it was booked, so a row of kept figures is a row a
		// person can read as numbers.
		for j := range laid {
			if !hasRoom(laid[:j], laid[j], gap) {
				t.Errorf("the %dth figure kept is painted over one laid before it", j)
			}
		}
	}
}

// Giving way is for the crowded ladder, not an excuse to leave the named grid
// unnumbered: the handful of rings a reading is worked between has always had
// room for every figure on a chart the size an app draws it at.
func TestNamedGridKeepsEveryFigure(t *testing.T) {
	d := disk{CX: 160, CY: 160, R: 160}
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		gap := figureGap(pal)
		want := netSlots(d, pal, DefaultResistance(), DefaultReactance(), true, true)
		if len(want) != len(DefaultResistance())+len(DefaultReactance()) {
			t.Fatalf("the named grid lays out %d figures, want one for each of its rings and arcs", len(want))
		}
		var laid []slot
		for _, s := range want {
			if hasRoom(laid, s, gap) {
				laid = append(laid, s)
			}
		}
		if len(laid) != len(want) {
			t.Errorf("the named grid had to give up %d of its %d figures", len(want)-len(laid), len(want))
		}
	}
}

// The ratio a reading carries is written on the axis, and so is every
// resistance ring's figure. Where the two land together the ring gives way to
// the measurement, which is the thing a person came to the chart for, rather
// than painting half a glyph into it; where they do not, both are written.
func TestTheReadingTakesTheRoomOnItsOwnAxis(t *testing.T) {
	pal := flatPalette()
	d := disk{CX: 160, CY: 160, R: 160}
	// A load of 0.35 + j0.9 stands a ratio of 5.33 off the matched centre, and
	// the r = 5 ring is numbered on the way out to almost the same pixel.
	ch := newChart(Props{Points: []Point{{Z: Z{R: 0.35, X: 0.9}, VSWR: true}}})
	laid := ch.bookReading(pal, d)
	if len(laid) != 1 {
		t.Fatalf("the reading booked %d figures, want its ratio's", len(laid))
	}
	if hasRoom(laid, netSlots(d, pal, []float64{5}, nil, true, false)[0], figureGap(pal)) {
		t.Error("the r = 5 figure was given room over the ratio written there")
	}
	// The ring two rungs in is nowhere near it and is numbered as ever, and a
	// chart with no reading takes no room at all.
	if !hasRoom(laid, netSlots(d, pal, []float64{2}, nil, true, false)[0], figureGap(pal)) {
		t.Error("the r = 2 figure gave way to a ratio written nowhere near it")
	}
	plain := newChart(Props{}).bookReading(pal, d)
	if len(plain) != 0 {
		t.Errorf("a chart with nothing to read booked %d figures", len(plain))
	}
}
