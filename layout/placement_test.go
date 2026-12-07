package layout

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDock(t *testing.T) {
	for _, tc := range []struct {
		name string
		side DockSide
	}{{"right", DockRight}, {"bottom", DockBottom}} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			clicked := 0
			tt := ui.NewTester(func() {
				ui.Box().Style(s.Width(400), s.Height(200), s.Position(s.Relative)).Children(func() {
					ui.Button("Canvas").Style(s.Width(s.Fill), s.Height(s.Fill)).OnClick(func() {
						clicked++
					})
					Dock(tc.side, open.Get, func() { ui.Text("Inspector") })
				})
			}, 400, 200)
			tt.Frame()
			settles(t, tt, "Dock open")
			initial := find(t, tt, "Inspector")
			if tc.side == DockRight && abs(initial.X+initial.W-400) > 16 {
				t.Errorf("right root at %v", initial)
			}
			open.Set(false)
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			settles(t, tt, "Dock exit")
			if tt.HasText("Inspector") {
				t.Error("closed dock remains")
			}
			if err := tt.Click("Canvas"); err != nil {
				t.Fatal(err)
			}
			if clicked != 1 {
				t.Error("closed dock blocked the canvas")
			}
			open.Set(true)
			tt.Frame()
			settles(t, tt, "Dock enter")
			find(t, tt, "Inspector")
		})
	}
}

func TestRail(t *testing.T) {
	active, changed := 0, 0
	pad := float32(0)
	items := []RailItem{{Icon: "house", Label: "Home"}, {Icon: "search", Label: "Search"}}
	tt := ui.NewTester(func() {
		c := ui.Current()
		pad = c.Theme().Space(2)
		Rail(items, &active).OnChange(func() { changed++ })
	}, 300, 200)
	if home := find(t, tt, "Home"); abs(home.X-pad) > 0.5 {
		t.Errorf("rail stretched, first slot at %v", home)
	}
	taps := fresh(sound.Tap)
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "Rail selection")
	if active != 1 || changed != 1 || count(sound.Tap) != taps+1 {
		t.Errorf("active %d, changed %d, cues %d", active, changed, count(sound.Tap)-taps)
	}
	quiet(t, tt)
}

func TestTiles(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Tiles(80, []func(){
				func() { ui.Text("One") },
				func() { ui.Text("Two") },
			})
		})
	}, 300, 200)
	one, two := find(t, tt, "One"), find(t, tt, "Two")
	if one.Y != two.Y || two.X <= one.X {
		t.Errorf("tile positions %v %v", one, two)
	}
	movePtr(tt, one.X+one.W/2, one.Y+one.H/2)
	settles(t, tt, "Tile lift")
	quiet(t, tt)
}

func TestShowcase(t *testing.T) {
	tt := ui.NewTester(func() {
		Showcase(func() { ui.Text("Featured") })
	}, 300, 200)
	settles(t, tt, "Showcase")
	r := find(t, tt, "Featured")
	if got := r.X + r.W/2; abs(got-150) > 1 {
		t.Errorf("content center %v", got)
	}
	quiet(t, tt)
}

func TestRatio(t *testing.T) {
	weights := ui.NewSignal([2]float32{1, 3})
	tt := ui.NewTester(func() {
		ui.DynamicOn(weights.Get, func(w [2]float32) {
			Ratio([]float32{w[0], w[1]}, []func(){func() { ui.Text("A") }, func() { ui.Text("B") }})
		})
	}, 400, 200)
	before := find(t, tt, "B").X
	weights.Set([2]float32{3, 1})
	tt.Frame()
	settles(t, tt, "Ratio weights")
	if after := find(t, tt, "B").X; after <= before {
		t.Errorf("second column moved from %v to %v", before, after)
	}
	quiet(t, tt)
}

func TestResponsive(t *testing.T) {
	width := ui.NewSignal(float32(500))
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(func() float32 { return width.Get() })).Children(func() {
			Responsive(400, []func(){func() { ui.Text("A") }, func() { ui.Text("B") }})
		})
	}, 600, 300)
	tt.Advance(time2s)
	a, b := find(t, tt, "A"), find(t, tt, "B")
	if a.Y != b.Y {
		t.Errorf("wide items stacked: %v %v", a, b)
	}
	width.Set(250)
	tt.Frame()
	settles(t, tt, "Responsive stack")
	a, b = find(t, tt, "A"), find(t, tt, "B")
	if b.Y <= a.Y {
		t.Errorf("narrow items remained inline: %v %v", a, b)
	}
	quiet(t, tt)
}

func TestBreakpoint(t *testing.T) {
	var th ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		th = *c.Theme()
		Breakpoint(
			func() {
				// TODO(mygo 1.0): .Background(th.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Label("Compact").Style(s.Width(100), s.Height(100)).Style(s.Background(th.Accent))
			},
			func() {
				// TODO(mygo 1.0): .Background(th.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Label("Regular").Style(s.Width(100), s.Height(100)).Style(s.Background(th.Danger))
			},
			func() {
				// TODO(mygo 1.0): .Background(th.Success) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Label("Wide").Style(s.Width(100), s.Height(100)).Style(s.Background(th.Success))
			},
		)
	}, 500, 200)
	tt.Advance(time2s)
	if img := tt.Image(); !near(img, 50, 50, th.Accent) {
		t.Error("compact slot missing")
	}
	tt.Resize(800, 200)
	if !framePending(tt) {
		t.Error("regular slot did not cross-fade")
	}
	if img := tt.Image(); !near(img, 50, 50, th.Accent) {
		t.Error("regular slot arrived opaque")
	}
	tt.Advance(time2s)
	if !tt.HasText("Regular") || tt.HasText("Compact") || !near(tt.Image(), 50, 50, th.Danger) {
		t.Errorf("regular texts %q", tt.Texts())
	}
	tt.Resize(1100, 200)
	if !framePending(tt) {
		t.Error("wide slot did not cross-fade")
	}
	if img := tt.Image(); !near(img, 50, 50, th.Danger) {
		t.Error("wide slot arrived opaque")
	}
	tt.Advance(time2s)
	if !tt.HasText("Wide") || tt.HasText("Regular") || !near(tt.Image(), 50, 50, th.Success) {
		t.Errorf("wide texts %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestStage(t *testing.T) {
	var th ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		th = *c.Theme()
		ui.Column().Style(s.Width(400), s.Height(300)).Children(func() {
			Stage(200, 100, func() {
				// TODO(mygo 1.0): .Background(th.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(th.Accent))
			})
		})
	}, 400, 300)
	settles(t, tt, "Stage scale")
	tt.Advance(time2s)
	img := tt.Image()
	if !near(img, 390, 150, th.Accent) || !near(img, 10, 10, th.Surface) {
		t.Error("content was not scaled and letterboxed")
	}
	quiet(t, tt)
}

func TestCorner(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(300), s.Height(200)).Children(func() {
			Corner(CornerTopRight, func() { ui.Text("Badge") })
		})
	}, 300, 200)
	settles(t, tt, "Corner pop")
	r := find(t, tt, "Badge")
	if r.X < 150 || r.Y > 100 {
		t.Errorf("badge at %v", r)
	}
	quiet(t, tt)
}

func TestFloat(t *testing.T) {
	pos := ui.NewSignal([2]float32{40, 30})
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(300), s.Height(200)).Children(func() {
			Float(func() float32 { return pos.Get()[0] }, func() float32 { return pos.Get()[1] }, func() { ui.Text("Pin") })
		})
	}, 300, 200)
	r := find(t, tt, "Pin")
	if abs(r.X-pos.Get()[0]) > 0.5 || abs(r.Y-pos.Get()[1]) > 0.5 {
		t.Errorf("pin at %v", r)
	}
	pos.Set([2]float32{160, 80})
	tt.Frame()
	settles(t, tt, "Float offset")
	r = find(t, tt, "Pin")
	if abs(r.X-pos.Get()[0]) > 0.5 || abs(r.Y-pos.Get()[1]) > 0.5 {
		t.Errorf("moved pin at %v", r)
	}
	quiet(t, tt)
}
