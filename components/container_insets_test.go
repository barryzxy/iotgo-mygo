package components

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// insetProbe 是容器包住的内容：内容往右下角偏移多少，容器就往里缩多少。
// 量数值而不是扫像素，因为档位要管的是内衬，不是颜色。
func insetProbe(c *ui.Context, name string) {
	ui.Box(c).Size(10, 10).Label(name)
}

// insets reads each container's own padding by comparing it with its content.
// 容器外面那层紧贴的 Box 给出外框，所以它的左上角就是容器边框所在的位置。
// 档位四边同值，因此纵向差与横向差都该等于 Pad；分开量是为了抓出只调了一边的写法。
func insets(t *testing.T, tt *ui.Tester, pairs [][2]string) map[string][2]float32 {
	t.Helper()
	out := make(map[string][2]float32, len(pairs))
	for _, p := range pairs {
		outer, okOuter := tt.Access(p[0])
		inner, okInner := tt.Access(p[1])
		if !okOuter || !okInner {
			t.Fatalf("%s or %s is not in the tree", p[0], p[1])
		}
		out[p[0]] = [2]float32{inner.Bounds.Y - outer.Bounds.Y, inner.Bounds.X - outer.Bounds.X}
	}
	return out
}

// nearTier allows a surface's own border DIP on top of the tier's number.
func nearTier(got, want float32) bool { return got >= want-0.5 && got <= want+1.5 }

// onTier is the strict version, for a container that draws no border of its own
// and therefore has nothing to blame but the tier it was given.
func onTier(got, want float32) bool { return got >= want-0.5 && got <= want+0.5 }

// TestCardRoleContainersShareOneInset is the container contract: everything
// that reads as a card - the layout surfaces and their peers in the other
// packages - lines its content up on the same inset, so a screen can mix them
// without a card looking tighter than the panel beside it. Before the tiers
// each surface picked its own number and the same page showed three.
//
// The tier is Space(3.5) on all four sides. Surfaces that draw a border sit one
// DIP further in than the bare ones, which is the border's own DIP rather than a
// second padding scale, so the group gets one DIP of slack.
func TestCardRoleContainersShareOneInset(t *testing.T) {
	var want float32
	view := func(c *ui.Context) {
		want = theme.InsetCard.Pad(c)
		ui.Column(c).Gap(12).Children(func() {
			ui.Box(c).Label("box-card").Children(func() {
				layout.Card(c, func() { insetProbe(c, "in-card") })
			})
			ui.Box(c).Label("box-panel").Children(func() {
				layout.Panel(c, func() { insetProbe(c, "in-panel") })
			})
			ui.Box(c).Label("box-well").Children(func() {
				layout.Well(c, func() { insetProbe(c, "in-well") })
			})
			ui.Box(c).Label("box-inset").Children(func() {
				layout.Inset(c, func() { insetProbe(c, "in-inset") })
			})
		})
	}
	tt := ui.NewTester(view, 400, 600)
	tt.Advance(2 * time.Second)
	got := insets(t, tt, [][2]string{
		{"box-card", "in-card"},
		{"box-panel", "in-panel"},
		{"box-well", "in-well"},
		{"box-inset", "in-inset"},
	})
	for _, name := range []string{"box-card", "box-panel", "box-well", "box-inset"} {
		in := got[name]
		if !nearTier(in[0], want) || !nearTier(in[1], want) {
			t.Errorf("%s insets %v, want %v on both axes plus at most a border DIP", name, in, want)
		}
	}
}

// TestRowAndBarRolesKeepTheirTiers keeps a list row and a bar from drifting
// onto the card's numbers: a row is one line of content so it packs tighter,
// and a bar has to stay clear of the face-height contract's line.
func TestRowAndBarRolesKeepTheirTiers(t *testing.T) {
	var rows, bars float32
	view := func(c *ui.Context) {
		rows, bars = theme.InsetRow.Pad(c), theme.InsetBar.Pad(c)
		ui.Column(c).Gap(12).Children(func() {
			ui.Box(c).Label("box-grouped").Children(func() {
				layout.Grouped(c, []func(){func() { insetProbe(c, "in-row") }})
			})
			ui.Box(c).Label("box-island").Children(func() {
				layout.Island(c, func() { insetProbe(c, "in-island") })
			})
			ui.Box(c).Label("box-bar").Children(func() {
				layout.Bar(c, func() { insetProbe(c, "in-bar") }, nil, nil)
			})
		})
	}
	tt := ui.NewTester(view, 500, 400)
	tt.Advance(2 * time.Second)
	for _, p := range [][2]string{{"box-grouped", "in-row"}, {"box-island", "in-island"}} {
		in := insets(t, tt, [][2]string{p})[p[0]]
		if !nearTier(in[0], rows) || !nearTier(in[1], rows) {
			t.Errorf("%s insets %v, want %v plus at most a border DIP", p[0], in, rows)
		}
	}
	bar := insets(t, tt, [][2]string{{"box-bar", "in-bar"}})["box-bar"]
	if !onTier(bar[0], bars) || !onTier(bar[1], bars) {
		t.Errorf("Bar insets %v, want %v", bar, bars)
	}
	if bars >= rows {
		t.Error("bar tier is no tighter than the row tier")
	}
}
