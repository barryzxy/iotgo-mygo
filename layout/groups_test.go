package layout

import (
	"math"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShelf(t *testing.T) {
	tt := uitest.Open(t, func() {
		Shelf("Recent", ShelfOptions{}, func() { ui.Text("Album") })
	}, 400, 200)
	r := find(t, tt, "See all")
	movePtr(tt, r.X+r.W/2, r.Y+r.H/2)
	settles(t, tt, "Shelf hover")
	taps := fresh(sound.Tap)
	if err := tt.Click("See all"); err != nil {
		t.Fatal(err)
	}
	if count(sound.Tap) != taps+1 {
		t.Errorf("see all tap cues %d", count(sound.Tap)-taps)
	}
	find(t, tt, "Album")
	quiet(t, tt)
}

func TestIsland(t *testing.T) {
	two := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			Island(func() {
				ui.Text("One")
				ui.Show(two.Get, func() { ui.Text("Two") })
			})
		})
	}, 300, 200)
	two.Set(true)
	tt.Frame()
	settles(t, tt, "Island resize")
	if find(t, tt, "Two").X <= find(t, tt, "One").X {
		t.Error("new content did not join the pill")
	}
	quiet(t, tt)
}

func TestBoard(t *testing.T) {
	tt := uitest.Open(t, func() {
		columns := []func(){
			func() { ui.Text("Backlog") },
			func() { ui.Text("Doing") },
		}
		Board(columns)
	}, 400, 200)
	settles(t, tt, "Board columns")
	backlog, doing := find(t, tt, "Backlog"), find(t, tt, "Doing")
	if doing.X <= backlog.X || doing.Y != backlog.Y {
		t.Errorf("columns at %v %v", backlog, doing)
	}
	quiet(t, tt)
}

func TestLadder(t *testing.T) {
	tt := uitest.Open(t, func() {
		Ladder([]func(){func() { ui.Text("One") }, func() { ui.Text("Two") }})
	}, 300, 200)
	settles(t, tt, "Ladder rows")
	one, two := find(t, tt, "One"), find(t, tt, "Two")
	if one.X+one.W >= two.X || two.Y <= one.Y {
		t.Errorf("rows did not alternate: %v %v", one, two)
	}
	quiet(t, tt)
}

func TestGrouped(t *testing.T) {
	n := ui.NewSignal(2)
	rows := []func(){
		func() { ui.Text("First") },
		func() { ui.Text("Second") },
		func() { ui.Text("Third") },
	}
	tt := uitest.Open(t, func() {
		ui.DynamicOn(n.Get, func(count int) {
			Grouped(rows[:count])
		})
	}, 300, 200)
	n.Set(3)
	tt.Frame()
	settles(t, tt, "Grouped enter")
	find(t, tt, "Third")
	n.Set(1)
	tt.Frame()
	settles(t, tt, "Grouped exit")
	if tt.HasText("Second") || tt.HasText("Third") {
		t.Errorf("removed rows remain: %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestSheet(t *testing.T) {
	tt := uitest.Open(t, func() {
		Sheet(func() { ui.Text("Letter") })
	}, 500, 300)
	settles(t, tt, "Sheet arrival")
	find(t, tt, "Letter")
	quiet(t, tt)
}

func TestLayoutValidation(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	none := func() {}
	items := []RailItem{{Icon: "house", Label: "Home"}}
	cases := map[string]func(){
		"Gutter negative":     func() { Gutter(-1) },
		"Gutter NaN":          func() { Gutter(nan) },
		"Tiles zero":          func() { Tiles(0, nil) },
		"Tiles Inf":           func() { Tiles(inf, nil) },
		"Ratio mismatch":      func() { Ratio([]float32{1}, nil) },
		"Ratio negative":      func() { Ratio([]float32{-1}, []func(){none}) },
		"Ratio NaN":           func() { Ratio([]float32{nan}, []func(){none}) },
		"Ratio zero sum":      func() { Ratio([]float32{0}, []func(){none}) },
		"Responsive zero":     func() { Responsive(0, nil) },
		"Responsive Inf":      func() { Responsive(inf, nil) },
		"Stage zero":          func() { Stage(0, 10, none) },
		"Stage NaN":           func() { Stage(10, nan, none) },
		"Float NaN":           func() { Float(func() float32 { return nan }, func() float32 { return 0 }, none) },
		"Float Inf":           func() { Float(func() float32 { return 0 }, func() float32 { return inf }, none) },
		"Collapsible nil":     func() { Collapsible("Collapsible", nil, none) },
		"Rail empty":          func() { Rail(nil, new(int)) },
		"Rail nil":            func() { Rail(items, nil) },
		"Rail out of range":   func() { i := 1; Rail(items, &i) },
		"Dock invalid side":   func() { Dock(DockSide(9), func() bool { return true }, none) },
		"Corner invalid spot": func() { Corner(CornerSpot(9), none) },
	}
	for what, build := range cases {
		panics(t, what, func() { ui.Render(func() { build() }, 10, 10, 1) })
	}
}
