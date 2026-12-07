package kit

import (
	"bytes"
	"fmt"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func near(img *image.RGBA, x, y int, want style.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

func lum(r, g, b uint8) int { return int(r)*2126 + int(g)*7152 + int(b)*722 }

func count(cue sound.Cue) int {
	n := 0
	for _, c := range sound.Recent() {
		if c == cue {
			n++
		}
	}
	return n
}

// posed poses an accent box at (50,50).
func posed(pose func(ui.Element) ui.Element, bg, fill *style.Color) func(*ui.Context) {
	return func() {
		*bg, *fill = style.Palette.Background, style.Palette.Accent
		ui.Box().Size(200, 200).Style(style.Padding(50), style.Background(style.Palette.Background)).Children(func() {
			pose(ui.Box().Size(100, 100).Style(style.Background(style.Palette.Accent)))
		})
	}
}

func TestPressShrinks(t *testing.T) {
	var bg, fill style.Color
	tt := ui.NewTester(posed(Press, &bg, &fill), 200, 200)
	if !near(tt.Image(), 50, 50, fill) {
		t.Fatal("corner not filled at rest")
	}
	tt.Press(100, 100)
	tt.Advance(time.Second)
	if !near(tt.Image(), 50, 50, bg) {
		t.Error("corner still filled while pressed")
	}
	tt.Release(100, 100)
	tt.Advance(time.Second)
	if !near(tt.Image(), 50, 50, fill) {
		t.Error("corner not refilled after release")
	}
}

func TestLiftRaises(t *testing.T) {
	var bg, fill style.Color
	tt := ui.NewTester(posed(Lift, &bg, &fill), 200, 200)
	if !near(tt.Image(), 100, 149, fill) || !near(tt.Image(), 100, 48, bg) {
		t.Fatal("box not at rest")
	}
	tt.Move(100, 100)
	tt.Advance(time.Second)
	if !near(tt.Image(), 100, 149, bg) || !near(tt.Image(), 100, 48, fill) {
		t.Error("box not lifted 2 DIP on hover")
	}
}

func TestTransitionsEnterAndExit(t *testing.T) {
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	for name, tr := range map[string]ui.ElementTransition{"Enter": Enter, "Pop": Pop} {
		t.Run(name, func(t *testing.T) {
			var bg, fill style.Color
			show := false
			tt := ui.NewTester(func() {
				bg, fill = style.Palette.Background, style.Palette.Accent
				// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Size(100, 100).Style(style.Background(bg)).Children(func() {
					if show {
						// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
						ui.Box().Key("b").Size(100, 100).Style(style.Background(fill)).Transition(tr)
					}
				})
			}, 100, 100)
			show = true
			tt.Frame()
			if !tt.FramePending() || !near(tt.Image(), 2, 2, bg) {
				t.Fatal("entry did not start hidden")
			}
			tt.Advance(time.Second)
			if tt.FramePending() || !near(tt.Image(), 2, 2, fill) {
				t.Fatal("entry did not settle")
			}
			show = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("exit did not animate")
			}
			tt.Advance(time.Second)
			if tt.FramePending() || !near(tt.Image(), 2, 2, bg) {
				t.Error("exit did not settle")
			}
		})
	}
}

func TestClickedPlaysOnce(t *testing.T) {
	n := 0
	before := count(sound.Tap)
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if Clicked(ui.Button("Go"), sound.Tap) {
			n++
		}
	}, 200, 100)
	if count(sound.Tap) != before {
		t.Fatal("cue played without a click")
	}
	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	if n != 1 || count(sound.Tap) != before+1 {
		t.Errorf("clicks %d, taps %d, want 1 and %d", n, count(sound.Tap), before+1)
	}
}

func TestChangedPlaysOnce(t *testing.T) {
	n, on := 0, false
	before := count(sound.Toggle)
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if Changed(ui.Checkbox(&on, "Box"), sound.Toggle) {
			n++
		}
	}, 200, 100)
	if err := tt.Click("Box"); err != nil {
		t.Fatal(err)
	}
	if !on || n != 1 || count(sound.Toggle) != before+1 {
		t.Errorf("on %v, changes %d, toggles %d", on, n, count(sound.Toggle)-before)
	}
}

func TestCardSurface(t *testing.T) {
	var th ui.Theme
	img := ui.Render(func() {
		c := ui.Current()
		th = *c.Theme()
		// TODO(mygo 1.0): .Background(th.Background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Size(140, 140).Style(style.Padding(20), style.Background(th.Background)).Children(func() {
			Card().Size(100, 100)
		})
	}, 140, 140, 1)
	if !near(img, 70, 70, th.Background) {
		t.Error("card face is not Background")
	}
	if !near(img, 20, 70, th.Border) {
		t.Error("card edge is not Border")
	}
	p, q := img.RGBAAt(70, 120), img.RGBAAt(70, 135)
	if lum(p.R, p.G, p.B) >= lum(q.R, q.G, q.B) {
		t.Error("card casts no shadow")
	}
}

func TestMutedColor(t *testing.T) {
	var th ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		th = *c.Theme()
		// TODO(mygo 1.0): .Background(th.Background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Grow(1), style.Background(th.Background)).Children(func() {
			Muted("Note")
		})
	}, 200, 100)
	r, ok := tt.Find("Note")
	if !ok {
		t.Fatal("Note not shown")
	}
	img, floor, inked := tt.Image(), lum(th.TextMuted.R, th.TextMuted.G, th.TextMuted.B), false
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if l := lum(p.R, p.G, p.B); l < floor-40000 {
				t.Fatalf("pixel at %d,%d darker than TextMuted", x, y)
			}
			inked = inked || !near(img, x, y, th.Background)
		}
	}
	if !inked {
		t.Error("Note drew nothing")
	}
}

func TestNumeric(t *testing.T) {
	text := "12"
	tt := ui.NewTester(func() { Numeric(text) }, 200, 100)
	text = "13"
	tt.Frame()
	if !tt.FramePending() {
		t.Error("digit change did not animate")
	}
	tt.Advance(time.Second)
	if !tt.HasText("13") || tt.FramePending() {
		t.Errorf("texts %q, pending %v", tt.Texts(), tt.FramePending())
	}
}

func TestLog(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	Log("button", "click", "count", 2)
	if s := buf.String(); !strings.Contains(s, `msg="crychic: button click" count=2`) {
		t.Errorf("log = %q", s)
	}
}

func TestArriveFadesIn(t *testing.T) {
	for _, delay := range []time.Duration{0, 200 * time.Millisecond} {
		var bg, fill style.Color
		tt := ui.NewTester(func() {
			bg, fill = style.Palette.Background, style.Palette.Accent
			// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Size(100, 100).Style(style.Background(bg)).Children(func() {
				// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				Arrive(ui.Box().Size(100, 100).Style(style.Background(fill)), style.Transform{}, delay)
			})
		}, 100, 100)
		if !tt.FramePending() || !near(tt.Image(), 50, 50, bg) {
			t.Fatalf("delay %v: box shown before it arrived", delay)
		}
		tt.Advance(delay + 100*time.Millisecond)
		if near(tt.Image(), 50, 50, bg) || near(tt.Image(), 50, 50, fill) {
			t.Errorf("delay %v: box not mid-fade", delay)
		}
		tt.Advance(time.Second)
		if tt.FramePending() || !near(tt.Image(), 50, 50, fill) {
			t.Errorf("delay %v: box did not settle", delay)
		}
	}
}

func TestShade(t *testing.T) {
	if s := Shade(0.5); s.R != 0 || s.G != 0 || s.B != 0 || s.A != 128 {
		t.Errorf("Shade(0.5) = %+v", s)
	}
}

func TestSettleRebuildsWhenLayoutMoves(t *testing.T) {
	var w, prev, used float32 = 40, 0, 0
	builds := 0
	tt := ui.NewTester(func() {
		builds++
		b := ui.Box().Style(style.Width(style.Fill), style.MaxWidth(w), style.Height(10))
		used = prev
		prev = b.LayoutBounds().W
		Settle(b, []float32{used}, func() []float32 { return []float32{b.LayoutBounds().W} })
	}, 100, 100)
	if builds != 3 || used != 40 {
		t.Fatalf("first frame: %d builds used %v, want 3 using 40", builds, used)
	}
	builds = 0
	tt.Frame()
	if builds != 1 {
		t.Errorf("steady layout ran %d builds, want 1", builds)
	}
	builds, w = 0, 60
	tt.Frame()
	if builds != 3 || used != 60 {
		t.Errorf("changed layout: %d builds used %v, want 3 using 60", builds, used)
	}
	builds = 0
	tt.SetSize(50, 100)
	if builds != 3 || used != 50 {
		t.Errorf("resize: %d builds used %v, want 3 using 50", builds, used)
	}
}

func TestSlideMovesTowardTheNewKey(t *testing.T) {
	key := 1
	tt := ui.NewTester(func() {
		Slide(key, func() { ui.Text(fmt.Sprint("page ", key)) })
	}, 200, 100)
	rest, _ := tt.Find("page 1")
	key = 2
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	in, ok := tt.Find("page 2")
	if !ok || !tt.FramePending() || in.X <= rest.X {
		t.Errorf("forward: page 2 at %v (ok %v), rest %v", in, ok, rest)
	}
	tt.Advance(2 * time.Second)
	key = 1
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	// Find clips, so entering from the left narrows.
	if back, _ := tt.Find("page 1"); back.W >= rest.W {
		t.Errorf("back: page 1 at %v, rest %v", back, rest)
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() || tt.HasText("page 2") {
		t.Error("slide did not settle on page 1")
	}
}

func TestSlideMirrorsRightToLeft(t *testing.T) {
	key := 1
	tt := ui.NewTester(func() {
		Slide(key, func() { ui.Text(fmt.Sprint("page ", key)) })
	}, 200, 100)
	tt.SetDirection(ui.RightToLeft)
	tt.Advance(time.Second)
	rest, _ := tt.Find("page 1")
	key = 2
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	if in, _ := tt.Find("page 2"); in.X+in.W >= rest.X+rest.W-1 {
		t.Errorf("right to left: page 2 at %v did not enter from the left, rest %v", in, rest)
	}
}

func TestInsideClipsToRoundedBox(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Margin(20, 0, 0, 20)).Size(100, 60).Draw(Inside(12, func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X - 20, Y: r.Y - 20, W: r.W + 40, H: r.H + 40}, style.Palette.Danger, 0)
		}))
	}, 200, 120)
	th, img := ui.LightTheme(), tt.Image()
	is := func(x, y int, k style.Color) bool {
		p := img.RGBAAt(x, y)
		return p.R == k.R && p.G == k.G && p.B == k.B
	}
	if !is(70, 50, th.Danger) || !is(10, 50, th.Background) || !is(20, 20, th.Background) || !is(150, 50, th.Background) {
		t.Errorf("center %v, left %v, corner %v, right %v", img.RGBAAt(70, 50), img.RGBAAt(10, 50), img.RGBAAt(20, 20), img.RGBAAt(150, 50))
	}
}

func TestRestingAfterRelease(t *testing.T) {
	var rest []bool
	drag := ui.Point{}
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): .Draggable takes a *ui.Signal[ui.Point] in 1.0, not a pointer: keep drag in a signal and pass it
		b := ui.Box().Label("Knob").Size(40, 40).Draggable(&drag, ui.DraggableOptions{Snap: func(ui.Point) ui.Point { return ui.Point{} }})
		rest = append(rest, Resting(b))
	}, 300, 200)
	if !rest[len(rest)-1] {
		t.Fatal("not resting before any drag")
	}
	tt.Press(20, 20)
	for i := 1; i <= 5; i++ {
		tt.Move(20+float32(i)*10, 20)
		tt.Advance(16 * time.Millisecond)
	}
	if rest[len(rest)-1] {
		t.Error("resting while held")
	}
	tt.Release(70, 20)
	tt.Frame()
	if rest[len(rest)-1] {
		t.Error("resting while springing back")
	}
	tt.Advance(2 * time.Second)
	if !rest[len(rest)-1] {
		t.Error("not resting after it came back")
	}
}
