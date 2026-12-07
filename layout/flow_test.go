package layout

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCollapse(t *testing.T) {
	open := ui.NewSignal(true)
	var root ui.Element
	tt := ui.NewTester(func() {
		root = Collapse(open.Get, func() { ui.Box().Label("Body").Style(s.Width(100), s.Height(100)) })
	}, 300, 200)
	tt.Frame()
	height := root.LayoutBounds().H
	if height != 100 {
		t.Fatalf("open height %v", height)
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	height = root.LayoutBounds().H
	if height <= 0 || height >= 100 {
		t.Errorf("closing height jumped to %v", height)
	}
	settles(t, tt, "Collapse exit")
	if tt.HasText("Body") {
		t.Error("closed content remains")
	}
	open.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	height = root.LayoutBounds().H
	if height <= 0 || height >= 100 {
		t.Errorf("opening height jumped to %v", height)
	}
	settles(t, tt, "Collapse enter")
	find(t, tt, "Body")
}

func TestReveal(t *testing.T) {
	tt := ui.NewTester(func() {
		Reveal(func() { ui.Text("Revealed") })
	}, 300, 200)
	settles(t, tt, "Reveal")
	find(t, tt, "Revealed")
}

func TestDivider(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Divider(DividerOptions{Label: "or"})
			Divider(DividerOptions{})
		})
	}, 300, 200)
	settles(t, tt, "Divider growth")
	if !tt.HasText("or") {
		t.Error("label missing")
	}
}

func TestVDivider(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Height(30)).Children(func() {
			ui.Text("Left")
			VDivider()
			ui.Text("Right")
		})
	}, 300, 200)
	settles(t, tt, "VDivider growth")
	if find(t, tt, "Right").X <= find(t, tt, "Left").X {
		t.Error("divider disturbed the row")
	}
}

func TestGutter(t *testing.T) {
	n := float32(2)
	var gap float32
	tt := ui.NewTester(func() {
		c := ui.Current()
		gap = c.Theme().Space(n)
		ui.Row().Children(func() {
			ui.Text("Left")
			Gutter(n)
			ui.Text("Right")
		})
	}, 300, 200)
	check := func() {
		t.Helper()
		l, r := find(t, tt, "Left"), find(t, tt, "Right")
		if got := r.X - (l.X + l.W); abs(got-gap) > 0.5 {
			t.Errorf("gap %v, want %v", got, gap)
		}
	}
	check()
	n = 6
	tt.Frame()
	settles(t, tt, "Gutter resize")
	check()
}

func TestBar(t *testing.T) {
	tt := ui.NewTester(func() {
		Bar(func() { ui.Text("Start") }, func() { ui.Text("Center") }, func() { ui.Text("End") })
	}, 400, 200)
	settles(t, tt, "Bar slots")
	start, center, end := find(t, tt, "Start"), find(t, tt, "Center"), find(t, tt, "End")
	if !(start.X < center.X && center.X < end.X) {
		t.Errorf("slot order %v %v %v", start, center, end)
	}
	if got := center.X + center.W/2; abs(got-200) > 1 {
		t.Errorf("center at %v", got)
	}
}

func TestPageHeader(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		PageHeader("Projects", PageHeaderOptions{
			Subtitle: "All projects",
			Actions: func() {
				ui.Button("New").OnClick(func() { clicked = true })
			},
		})
	}, 500, 200)
	settles(t, tt, "PageHeader")
	find(t, tt, "Projects")
	find(t, tt, "All projects")
	if err := tt.Click("New"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Error("action slot did not click")
	}
}

func TestPageFooter(t *testing.T) {
	tt := ui.NewTester(func() {
		PageFooter(func() { ui.Text("Terms") })
	}, 300, 200)
	settles(t, tt, "PageFooter")
	find(t, tt, "Terms")
}

func TestPane(t *testing.T) {
	open, changed := true, 0
	height := ui.NewSignal(float32(0))
	tt := ui.NewTester(func() {
		root := Collapsible("Properties", &open, func() { ui.Box().Label("Width").Style(s.Width(100), s.Height(100)) }).
			OnChange(func() { changed++ })
		kit.Settle(root, []float32{height.Get()}, func() []float32 {
			height.Set(root.LayoutBounds().H)
			return []float32{height.Get()}
		})
	}, 300, 200)
	tt.Frame()
	openHeight := height.Get()
	header := find(t, tt, "Properties")
	closedHeight := header.Y + header.H
	taps := count(sound.Toggle)
	if err := tt.Click("Properties"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if h := height.Get(); h <= closedHeight || h >= openHeight {
		t.Errorf("closing pane height jumped to %v, want %v to %v", h, closedHeight, openHeight)
	}
	settles(t, tt, "Collapsible close")
	if open || changed != 1 || count(sound.Toggle) != taps+1 || tt.HasText("Width") {
		t.Errorf("open %v, changed %d, cues %d", open, changed, count(sound.Toggle)-taps)
	}
	if err := tt.Click("Properties"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if h := height.Get(); h <= closedHeight || h >= openHeight {
		t.Errorf("opening pane height jumped to %v, want %v to %v", h, closedHeight, openHeight)
	}
	settles(t, tt, "Collapsible open")
	if !open || changed != 2 || count(sound.Toggle) != taps+2 {
		t.Errorf("reopen: open %v, changed %d", open, changed)
	}
	find(t, tt, "Width")
}
