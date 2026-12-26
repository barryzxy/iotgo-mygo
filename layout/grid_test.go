package layout

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func block(label string, h float32) func() {
	return func() { ui.Column().Style(s.Height(h)).Children(func() { ui.Text(label) }) }
}

func blockH(label string, h func() float32) func() {
	return func() { ui.Column().Style(s.Height(h)).Children(func() { ui.Text(label) }) }
}

func TestMasonryFillsShortest(t *testing.T) {
	tt := uitest.Open(t, func() {
		Masonry(2, []func(){block("I0", 120), block("I1", 20), block("I2", 20), block("I3", 20)})
	}, 400, 400)
	tt.Advance(time2s)
	i0, i1, i2, i3 := find(t, tt, "I0"), find(t, tt, "I1"), find(t, tt, "I2"), find(t, tt, "I3")
	if i1.X == i0.X || i2.X != i1.X || i3.X != i1.X || !(i1.Y < i2.Y && i2.Y < i3.Y) {
		t.Errorf("placement %v %v %v %v", i0, i1, i2, i3)
	}
	panics(t, "0 columns", func() { ui.Render(func() { Masonry(0, nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestAutoGridColumns(t *testing.T) {
	tt := uitest.Open(t, func() {
		var items []func()
		for i := range 4 {
			items = append(items, block(fmt.Sprintf("G%d", i), 30))
		}
		AutoGrid(120, items)
	}, 412, 300)
	tt.Advance(time2s)
	g0, g1, g2, g3 := find(t, tt, "G0"), find(t, tt, "G1"), find(t, tt, "G2"), find(t, tt, "G3")
	if !(g0.X < g1.X && g1.X < g2.X) || g0.Y != g2.Y || g3.X != g0.X || g3.Y <= g0.Y {
		t.Errorf("not 3 columns: %v %v %v %v", g0, g1, g2, g3)
	}
	tt.Resize(260, 300)
	tt.Advance(time2s)
	if g1, g2 := find(t, tt, "G1"), find(t, tt, "G2"); g2.X != find(t, tt, "G0").X || g1.Y != find(t, tt, "G0").Y {
		t.Error("not 2 columns after resize")
	}
	panics(t, "minWidth 0", func() { ui.Render(func() { AutoGrid(0, nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestBentoSpans(t *testing.T) {
	tt := uitest.Open(t, func() {
		Bento(3, []BentoTile{
			{Cols: 2, Content: func() { ui.Text("Wide") }},
			{Content: func() { ui.Text("One") }},
			{Content: func() { ui.Text("Two") }},
		})
	}, 600, 300)
	w, one, two := find(t, tt, "Wide"), find(t, tt, "One"), find(t, tt, "Two")
	if one.Y != w.Y || one.X < 380 || two.Y <= w.Y || two.X > w.X+1 {
		t.Errorf("spans wrong: %v %v %v", w, one, two)
	}
	movePtr(tt, 500, 40)
	settles(t, tt, "Bento lift")
	panics(t, "span 4 of 3", func() {
		ui.Render(func() { Bento(3, []BentoTile{{Cols: 4}}) }, 10, 10, 1)
	})
	quiet(t, tt)
}

func TestClusterAligns(t *testing.T) {
	tt := uitest.Open(t, func() {
		Cluster(s.End, []func(){func() { ui.Text("Tail") }})
	}, 300, 100)
	if r := find(t, tt, "Tail"); abs(r.X+r.W-300) > 1 {
		t.Errorf("Tail ends at %v", r.X+r.W)
	}
	panics(t, "Stretch", func() { ui.Render(func() { Cluster(s.Stretch, nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestColumnsEqual(t *testing.T) {
	var gap float32
	n := ui.NewSignal(2)
	tt := uitest.Open(t, func() {
		c := ui.Current()
		gap = ui.Untrack(c.Theme).Space(4)
		items := []func(){func() { ui.Text("C0") }, func() { ui.Text("C1") }, func() { ui.Text("C2") }}
		ui.DynamicOn(n.Get, func(count int) { Columns(items[:count]) })
	}, 400, 100)
	if x := find(t, tt, "C1").X; abs(x-(200+gap/2)) > 0.5 {
		t.Errorf("C1 at %v", x)
	}
	n.Set(3)
	tt.Frame()
	settles(t, tt, "Columns width")
	if x := find(t, tt, "C1").X; abs(x-(400-2*gap)/3-gap) > 0.5 {
		t.Errorf("C1 at %v after a third column", x)
	}
	panics(t, "no items", func() { ui.Render(func() { Columns(nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestMasonryReplacesWhenAnItemShrinks(t *testing.T) {
	h0 := ui.NewSignal(float32(120))
	tt := uitest.Open(t, func() {
		items := []func(){
			blockH("I0", h0.Get),
			block("I1", 20),
			block("I2", 20),
		}
		Masonry(2, items)
	}, 400, 400)
	tt.Advance(time2s)
	if find(t, tt, "I2").X == find(t, tt, "I0").X {
		t.Fatal("I2 starts under I0")
	}
	x2 := find(t, tt, "I2").X
	h0.Set(10)
	tt.Frame()
	if find(t, tt, "I2").X != x2 {
		t.Error("I2 jumped instead of sliding")
	}
	tt.Advance(time2s)
	if find(t, tt, "I2").X != find(t, tt, "I0").X {
		t.Error("I2 stayed beside I0 after I0 shrank")
	}
	quiet(t, tt)
}

func TestMasonrySettlesOnAnEmptyItem(t *testing.T) {
	full := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		first := func() {
			ui.Show(full.Get, func() { ui.Box().Style(s.Height(120)) })
		}
		Masonry(2, []func(){first, block("I1", 20), block("I2", 20)})
	}, 400, 400)
	tt.Advance(time2s)
	full.Set(false)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if find(t, tt, "I2").Y >= find(t, tt, "I1").Y+20 {
		t.Error("I2 did not move into the emptied column")
	}
	quiet(t, tt)
}

func TestMasonrySettlesAtZeroWidth(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(0), s.Overflow(s.ClipX)).Children(func() {
			Masonry(2, []func(){block("I0", 40), block("I1", 20)})
		})
	}, 400, 400)
	tt.Advance(time2s)
	if framePending(tt) {
		t.Error("zero-width Masonry kept rebuilding")
	}
	quiet(t, tt)
}
