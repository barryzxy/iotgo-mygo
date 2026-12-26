package layout

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStackGapsAndResizes(t *testing.T) {
	more := ui.NewSignal(false)
	var gap float32
	tt := uitest.Open(t, func() {
		c := ui.Current()
		gap = ui.Untrack(c.Theme).Space(4)
		Stack(4, func() {
			ui.Text("Alpha")
			ui.Text("Beta")
			ui.Show(more.Get, func() { ui.Text("Gamma") })
		})
	}, 300, 300)
	a, b := find(t, tt, "Alpha"), find(t, tt, "Beta")
	if got := b.Y - (a.Y + a.H); abs(got-gap) > 0.5 {
		t.Errorf("gap %v, want %v", got, gap)
	}
	more.Set(true)
	tt.Frame()
	settles(t, tt, "Stack size")
	find(t, tt, "Gamma")
	quiet(t, tt)
}

func TestInlineWraps(t *testing.T) {
	var gap float32
	tt := uitest.Open(t, func() {
		c := ui.Current()
		gap = ui.Untrack(c.Theme).Space(2)
		Inline(2, func() {
			for _, s := range []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"} {
				ui.Text(s)
			}
		})
	}, 160, 300)
	a, b, e := find(t, tt, "Alpha"), find(t, tt, "Beta"), find(t, tt, "Epsilon")
	if got := b.X - (a.X + a.W); abs(got-gap) > 0.5 {
		t.Errorf("gap %v, want %v", got, gap)
	}
	if e.Y <= a.Y {
		t.Error("items did not wrap")
	}
	quiet(t, tt)
}

func TestLayersOverlapAndFade(t *testing.T) {
	tt := uitest.Open(t, func() {
		Layers([]func(){func() { ui.Text("Back") }, func() { ui.Text("Front") }})
	}, 300, 200)
	settles(t, tt, "Layers fade")
	if b, f := find(t, tt, "Back"), find(t, tt, "Front"); b.X != f.X || b.Y != f.Y {
		t.Errorf("layers apart: %v %v", b, f)
	}
	panics(t, "Layers(nil)", func() { ui.Render(func() { Layers(nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestCentered(t *testing.T) {
	tt := uitest.Open(t, func() {
		Centered(func() { ui.Text("Mid") })
	}, 300, 200)
	settles(t, tt, "Centered scale")
	r := find(t, tt, "Mid")
	if abs(r.X+r.W/2-150) > 1 || abs(r.Y+r.H/2-100) > 1 {
		t.Errorf("Mid at %v, not centered", r)
	}
	quiet(t, tt)
}

func TestContainerWidth(t *testing.T) {
	var pad, rem float32
	maxW := ui.NewSignal(float32(400))
	tt := uitest.Open(t, func() {
		// 从档位取，不写死数字：Container 的横向留白就是 InsetSection 那一档。
		c := ui.Current()
		pad, rem = theme.InsetSection.Pad(), ui.Untrack(c.Theme).Rem(64)
		Container(ContainerOptions{MaxWidthFrom: maxW.Get}, func() { ui.Text("Edge") })
	}, 1200, 200)
	if x := find(t, tt, "Edge").X; abs(x-((1200-maxW.Get())/2+pad)) > 0.5 {
		t.Errorf("content at %v", x)
	}
	maxW.Set(0)
	tt.Frame()
	settles(t, tt, "Container width")
	if x := find(t, tt, "Edge").X; abs(x-((1200-rem)/2+pad)) > 0.5 {
		t.Errorf("default width puts content at %v", x)
	}
	panics(t, "negative MaxWidth", func() {
		ui.Render(func() { Container(ContainerOptions{MaxWidth: -1}, nil) }, 10, 10, 1)
	})
	quiet(t, tt)
}

// inked finds ink in a column span of pixels.
func inked(tt *ui.Tester, x int, y0, y1 float32) bool {
	img := tt.Image()
	for y := max(int(y0), 0); y <= min(int(y1), img.Bounds().Dy()-1); y++ {
		if lum(img, x, y) < lum(img, 299, 199)-20000 {
			return true
		}
	}
	return false
}

// 发丝一帧就画满，而且自己不要帧：它不做进场，所以既不会在页面第一次装配时闪一下，
// 也不会在宿主反复重装配时跟着重播。回归的是右栏横线「不停渲染」——宿主连着端口时
// 每半秒推一格 rev，进场挂在装配上就是每半秒从左刷到右。
func TestSectionDividerIsStatic(t *testing.T) {
	rev := ui.NewSignal(0)
	tt := uitest.Open(t, func() {
		ui.DynamicOn(rev.Get, func(int) {
			Section("Title", func() { ui.Text("Body") })
		})
	}, 300, 200)
	tt.Frame()
	title, body := find(t, tt, "Title"), find(t, tt, "Body")
	if body.Y <= title.Y {
		t.Fatal("body above title")
	}
	if !inked(tt, 280, title.Y+title.H, body.Y-1) {
		t.Error("divider does not reach the right edge")
	}
	if framePending(tt) {
		t.Error("the divider asks for frames before anything moved it")
	}
	// 重装配一轮：发丝还是那条，不该又动起来，也不该塌成空白。
	rev.Set(1)
	tt.Frame()
	if framePending(tt) {
		t.Error("rebuilding the section replayed its divider")
	}
	if !inked(tt, 280, title.Y+title.H, body.Y-1) {
		t.Error("rebuilding left the divider blank")
	}
	quiet(t, tt)
}

func TestSurfaces(t *testing.T) {
	var th ui.Theme
	tt := uitest.Open(t, func() {
		c := ui.Current()
		th = *ui.Untrack(c.Theme)
		ui.Column().Style(style.Gap(10)).Children(func() {
			Panel(func() { ui.Box().Style(style.Width(100), style.Height(40)) })
			Inset(func() { ui.Box().Style(style.Width(100), style.Height(40)) })
			Well(func() { ui.Box().Style(style.Width(100), style.Height(40)) })
		})
	}, 300, 300)
	tt.Advance(time.Second)
	img := tt.Image()
	for _, p := range [][2]int{{60, 30}, {60, 100}, {60, 170}} {
		if !near(img, p[0], p[1], th.Surface) {
			t.Errorf("pixel %v is not Surface", p)
		}
	}
	tt.SetDark(true)
	tt.Frame()
	tt.Advance(time.Second / 5)
	if !framePending(tt) && !near(tt.Image(), 60, 100, ui.DarkTheme().Surface) {
		t.Error("Inset color did not animate to the dark theme")
	}
	tt.Advance(2 * time.Second)
	if !near(tt.Image(), 60, 100, ui.DarkTheme().Surface) {
		t.Error("Inset did not settle on the dark surface")
	}
	quiet(t, tt)
}

func TestCardLifts(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			Card(func() { ui.Box().Style(style.Width(100), style.Height(60)) })
		})
	}, 300, 200)
	movePtr(tt, 70, 50)
	settles(t, tt, "Card lift")
	quiet(t, tt)
}

func TestFrameClips(t *testing.T) {
	var th ui.Theme
	tt := uitest.Open(t, func() {
		c := ui.Current()
		th = *ui.Untrack(c.Theme)
		ui.Column().Style(style.Padding(20)).Children(func() {
			Frame(func() {
				ui.Box().Style(style.Width(100), style.Height(60)).Style(style.Background(th.Accent))
			})
		})
	}, 300, 200)
	settles(t, tt, "Frame fade")
	if img := tt.Image(); near(img, 20, 20, th.Accent) || !near(img, 70, 50, th.Accent) {
		t.Error("Frame did not clip its corner")
	}
	quiet(t, tt)
}

func TestAspectBox(t *testing.T) {
	var th ui.Theme
	tt := uitest.Open(t, func() {
		c := ui.Current()
		th = *ui.Untrack(c.Theme)
		ui.Column().Style(style.Width(300)).Children(func() {
			AspectBox(2, func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(th.Accent))
			})
		})
	}, 300, 300)
	if img := tt.Image(); !near(img, 150, 140, th.Accent) || near(img, 150, 160, th.Accent) {
		t.Error("AspectBox is not 300x150")
	}
	panics(t, "ratio 0", func() { ui.Render(func() { AspectBox(0, nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestAppFrame(t *testing.T) {
	tt := uitest.Open(t, func() {
		AppFrame(func() { ui.Text("Top") }, func() { ui.Text("Body") }, func() { ui.Text("Status") })
	}, 400, 300)
	top, body, st := find(t, tt, "Top"), find(t, tt, "Body"), find(t, tt, "Status")
	if !(top.Y < body.Y && body.Y < st.Y) {
		t.Errorf("order %v %v %v", top, body, st)
	}
	settles(t, tt, "AppFrame bars")
	mid := func(r ui.Rect) int { return int(r.X + r.W/2) }
	if !inked(tt, mid(top), top.Y-2, top.Y+top.H+2) || !inked(tt, mid(st), st.Y-2, st.Y+st.H+2) {
		t.Error("bars never arrived")
	}
	quiet(t, tt)
}

func TestHolyGrail(t *testing.T) {
	aside := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.DynamicOn(aside.Get, func(on bool) {
			s := HolyGrailSlots{
				Header: func() { ui.Text("Head") }, Nav: func() { ui.Text("Nav") },
				Main: func() { ui.Text("Main") }, Footer: func() { ui.Text("Foot") },
			}
			if on {
				s.Aside = func() { ui.Text("Aside") }
			}
			HolyGrail(s)
		})
	}, 600, 400)
	nav, main, side := find(t, tt, "Nav"), find(t, tt, "Main"), find(t, tt, "Aside")
	if !(nav.X < main.X && main.X < side.X) || find(t, tt, "Head").Y >= main.Y || find(t, tt, "Foot").Y <= main.Y {
		t.Error("slots out of place")
	}
	aside.Set(false)
	tt.Frame()
	settles(t, tt, "HolyGrail aside exit")
	if tt.HasText("Aside") {
		t.Error("aside still shown")
	}
	panics(t, "no Main", func() { ui.Render(func() { HolyGrail(HolyGrailSlots{}) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestRejectsBadNumbers(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	none := func() {}
	cases := map[string]func(){
		"Stack gap -1":        func() { Stack(-1, none) },
		"Stack gap NaN":       func() { Stack(nan, none) },
		"Inline gap Inf":      func() { Inline(inf, none) },
		"Container NaN":       func() { Container(ContainerOptions{MaxWidth: nan}, none) },
		"Container Inf":       func() { Container(ContainerOptions{MaxWidth: inf}, none) },
		"AspectBox NaN":       func() { AspectBox(nan, none) },
		"AspectBox Inf":       func() { AspectBox(inf, none) },
		"AutoGrid NaN":        func() { AutoGrid(nan, nil) },
		"AutoGrid Inf":        func() { AutoGrid(inf, nil) },
		"SplitPane size NaN":  func() { SplitPane(&nan, none, none) },
		"SplitStack size Inf": func() { SplitStack(&inf, none, none) },
		"SplitPane size -1":   func() { SplitPane(new(float32(-1)), none, none) },
		"SplitStack size -1":  func() { SplitStack(new(float32(-1)), none, none) },
	}
	for what, build := range cases {
		panics(t, what, func() { ui.Render(func() { build() }, 10, 10, 1) })
	}
}
