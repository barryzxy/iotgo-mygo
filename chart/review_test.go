package chart

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

func TestRestingPointerKeepsKeys(t *testing.T) {
	at := -1
	tt := uitest.Open(t, func() { Pie("Users", []string{"a", "b", "c"}, []float64{1, 1, 1}, &at, PieOptions{}) }, 500, 500)
	settles(t, tt, "pie")
	r := find(t, tt, "Users")
	tt.MoveTo(ui.Point{X: r.X + r.W/2 + 30, Y: r.Y + r.W/2 - 40})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	for range 3 {
		tt.Frame()
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if at != 1 {
		t.Errorf("Enter picked %d, want the key's 1", at)
	}
}

func TestWheelClickHitsPointer(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyEscape} {
		at := -1
		tt := uitest.Open(t, func() { Pie("Users", []string{"a", "b", "c"}, []float64{1, 1, 1}, &at, PieOptions{}) }, 500, 500)
		settles(t, tt, "pie")
		r := find(t, tt, "Users")
		x, y := r.X+r.W/2+30, r.Y+r.W/2-40
		tt.MoveTo(ui.Point{X: x, Y: y})
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		tt.Frame()
		before := baseline()
		for range 2 {
			tt.ClickAt(ui.Point{X: x, Y: y})
			tt.Frame()
		}
		if at != 0 {
			t.Errorf("after %v a click picked %d, want 0", key, at)
		}
		cues(t, before, sound.Select, sound.Select)
	}
}

func TestSunburstHitsShownAngles(t *testing.T) {
	at := -1
	tt := uitest.Open(t, func() {
		Sunburst("Users", []Node{{Name: "a", Value: 9}, {Name: "b", Value: 1}}, &at, SunburstOptions{})
	}, 500, 500)
	settles(t, tt, "sunburst")
	r := find(t, tt, "Users")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.W/2 + 60})
	tt.Frame()
	if at != 0 {
		t.Errorf("click on the shown a picked %d", at)
	}
}

func TestWheelHitsWhileGrowing(t *testing.T) {
	const ms = 150
	g := ui.EaseOut(float32(ms) / 700)
	two, nodes := []string{"a", "b"}, []Node{{Name: "a", Value: 1}, {Name: "b", Value: 1}}
	cases := []struct {
		name   string
		view   func(at *int)
		turn   float64
		reach  func(w float32) float32
		picked int
	}{
		{"Pie", func(at *int) { Pie("x", two, []float64{1, 1}, at, PieOptions{}) },
			1.5 * math.Pi * float64(g), func(w float32) float32 { return w / 4 }, 1},
		{"Sunburst", func(at *int) { Sunburst("x", nodes, at, SunburstOptions{}) },
			1.5 * math.Pi * float64(g), func(w float32) float32 { return w / 4 }, 1},
		{"PolarArea", func(at *int) { PolarArea("x", two, []float64{1, 1}, at, PolarAreaOptions{}) },
			0.5 * math.Pi, func(w float32) float32 { return w * 0.4 }, -1},
		{"RadialBars", func(at *int) { RadialBars("x", two, []float64{1, 1}, at, RadialBarsOptions{}) },
			1.3 * math.Pi, func(w float32) float32 { o := w/2 - 4; return o - o*0.75/2*0.4 }, -1},
	}
	if 1.5*float64(g) >= 1 {
		t.Fatalf("grow-in %v too far along for these spots", g)
	}
	for _, k := range cases {
		t.Run(k.name, func(t *testing.T) {
			at := -1
			tt := uitest.Open(t, func() { k.view(&at) }, 500, 500)
			r := find(t, tt, "x")
			tt.Advance(ms * time.Millisecond)
			d := k.reach(r.W)
			x := r.X + r.W/2 + d*float32(math.Sin(k.turn))
			y := r.Y + r.W/2 - d*float32(math.Cos(k.turn))
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.ClickAt(ui.Point{X: x, Y: y})
			tt.Frame()
			if at != k.picked {
				t.Errorf("click on the drawn shape picked %d, want %d", at, k.picked)
			}
			// 这一支不等动画（要的就是长到一半时点击），所以赶不上 settles 里的巡检，得自己补一句。
			quiet(t, tt)
		})
	}
}

func TestLiftedSliceHits(t *testing.T) {
	for _, donut := range []bool{false, true} {
		at := -1
		var size, outer, lift float32
		tt := uitest.Open(t, func() {
			c := ui.Current()
			th := ui.Untrack(c.Theme)
			size, lift = th.Space(56), th.Space(1.5)
			outer = size/2 - th.Space(2)
			if donut {
				Donut("x", []string{"a", "b"}, []float64{1, 1}, &at, DonutOptions{})
			} else {
				Pie("x", []string{"a", "b"}, []float64{1, 1}, &at, PieOptions{})
			}
		}, 500, 500)
		at = 0
		tt.Frame()
		settles(t, tt, "lift")
		r := find(t, tt, "x")
		at = -1
		tt.Frame()
		before := baseline()
		mid := mc.Pie([]float64{1, 1}, 0.02)[0].Mid()
		x, y := mc.Polar(r.X+r.W/2, r.Y+r.W/2, outer+lift/2, mid)
		tt.ClickAt(ui.Point{X: x, Y: y})
		tt.Frame()
		if at != 0 {
			t.Errorf("donut %v: click on the lifted strip picked %d", donut, at)
		}
		cues(t, before, sound.Select)
	}
}

// TestValuesGrowIn is TestC31GrowIn for the charts that read their values
// through an eased copy: the grow-in asks for frames, and the settled chart
// stops asking for them.
func TestValuesGrowIn(t *testing.T) {
	cases := []struct {
		name string
		view func()
	}{
		{"Sunburst", func() {
			Sunburst("x", []Node{{Name: "a", Value: 3}, {Name: "b", Value: 5}}, new(-1), SunburstOptions{})
		}},
		{"Violin", func() {
			Violin("x", []Group{{"a", []float64{1, 2.5, 3}}, {"b", []float64{0, 10}}}, new(-1), ViolinOptions{})
		}},
		{"Candles", func() {
			Candles("x", []Candle{{"a", 10, 14, 9, 13}, {"b", 13, 15, 10, 12}, {"c", 12, 16, 12, 15}}, new(-1), CandlesOptions{})
		}},
		{"BoxPlot", func() {
			BoxPlot("x", []Group{{"a", []float64{1.5, 2, 3, 4, 5}}, {"b", []float64{0, 5, 10}}}, new(-1), BoxPlotOptions{})
		}},
	}
	for _, k := range cases {
		t.Run(k.name, func(t *testing.T) {
			tt := uitest.Open(t, k.view, 500, 400)
			if !tt.FrameRequested() {
				t.Error("nothing grows in")
			}
			settles(t, tt, "chart")
		})
	}
}

func TestSankeyNodesGrow(t *testing.T) {
	tt := uitest.Open(t, func() {
		Sankey("x", []string{"Ads", "Site", "Buy"}, []Flow{{0, 1, 5}, {1, 2, 3}}, new(-1), SankeyOptions{})
	}, 500, 400)
	tt.Advance(100 * time.Millisecond)
	early := find(t, tt, "Ads: 5")
	settles(t, tt, "sankey")
	if late := find(t, tt, "Ads: 5"); early.H >= late.H-1 {
		t.Errorf("node did not grow: %v then %v", early, late)
	}
}

func TestFlatViolin(t *testing.T) {
	for _, d := range density([]float64{0, 0, 0}, []float64{-1, 0.2, 1}) {
		if math.IsNaN(d) || math.IsInf(d, 0) {
			t.Fatalf("density %v", d)
		}
	}
	if d := density([]float64{0, 0, 0}, []float64{-1, 0.2, 1}); d[1] <= 0 {
		t.Errorf("no sample reached the grid: %v", d)
	}
}

func TestLinePaintStaysInPlot(t *testing.T) {
	var accent s.Color
	tt := uitest.Open(t, func() {
		// The series is painted with s.Palette.Accent, a token the theme fills in
		// as it draws: the pixels hold the theme's color, not the token.
		accent = ui.Untrack(ui.Current().Theme).Accent
		ui.Column().Style(s.Padding(60)).Children(func() {
			Line("Visits", months, []Series{{Name: "Web", Values: []float64{8, 2, 10}}}, new(-1), LineOptions{})
		})
	}, 500, 400)
	r := find(t, tt, "Visits")
	// The line draws on across the grow-in, which is where a path that ignores
	// its clip shows above the plot.
	for range 10 {
		tt.Advance(16 * time.Millisecond)
		if n := inked(tt, ui.Rect{X: r.X, Y: 0, W: r.W, H: r.Y}, accent); n > 0 {
			t.Fatalf("%d series pixels above the plot", n)
		}
	}
	settles(t, tt, "line")
}

func TestTreemapNests(t *testing.T) {
	at := -1
	tt := uitest.Open(t, func() {
		Treemap("Disk", []Node{
			{Name: "Photos", Children: []Node{{Name: "Old", Value: 4}, {Name: "New", Value: 2}}},
			{Name: "Music", Value: 3},
		}, &at, TreemapOptions{})
	}, 500, 400)
	settles(t, tt, "treemap")
	parent, kid := find(t, tt, "Photos: 6"), find(t, tt, "Old: 4")
	if kid.X < parent.X || kid.Y <= parent.Y || kid.X+kid.W > parent.X+parent.W || kid.Y+kid.H > parent.Y+parent.H {
		t.Fatalf("child %v not inside parent %v", kid, parent)
	}
	click(t, tt, "Old: 4")
	tt.Frame()
	if at != 1 {
		t.Errorf("at %d, want the child's 1", at)
	}
	panics(t, "zero leaf", func() {
		render(func() { Treemap("x", []Node{{Name: "a"}}, new(-1), TreemapOptions{}) })
	})
}

func TestTipsTakeWords(t *testing.T) {
	candles := []Candle{{"Jan", 10, 14, 9, 13}, {"Feb", 13, 15, 11, 12}}
	tt := uitest.Open(t, func() {
		Candles("k", candles, new(-1), CandlesOptions{Tip: "%s: o %s h %s b %s c %s"})
		BoxPlot("b", []Group{{"Jan", []float64{1, 2, 3}}}, new(-1), BoxPlotOptions{Tip: "%s: mediana %s (%s–%s)"})
	}, 500, 700)
	settles(t, tt, "charts")
	find(t, tt, "Jan: o 10 h 14 b 9 c 13")
	find(t, tt, "Jan: mediana 2 (1.5–2.5)")
	tt = uitest.Open(t, func() {
		Violin("v", []Group{{"Jan", []float64{1, 2, 3}}, {"Feb", []float64{2, 4, 6}}}, new(-1), ViolinOptions{Tip: "%s: mediana %s, %d valores"})
	}, 500, 300)
	settles(t, tt, "violin")
	feb := find(t, tt, "Feb")
	tt.MoveTo(ui.Point{X: feb.X + feb.W/2, Y: 120})
	tt.Frame()
	if !tt.HasText("Feb: mediana 4, 3 valores") {
		t.Errorf("no tip in %q", tt.Texts())
	}
}
