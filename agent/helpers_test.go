package agent

import (
	"bytes"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(style.Padding(10), style.Gap(8)).Children(func() { view() }) }
}

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatalf("click %q: %v", s, err)
	}
}

// wantChecked 断言一颗按钮的勾选态，但先把手挪回角落再读。
// 带 Tooltip 的按钮在被指着时会把提示浮到最上层，而 Tester.find 自顶层往下走、
// 又取同文字的第一个节点，于是命中的是那条与按钮同名的提示而不是按钮本身，
// 读回来的 Checked 永远是 false。探针实测：指针停在按钮上时读到 false，
// 移到 (2,2) 后同一颗读到 true。所以要读勾选态，得先让 tips 走开。
func wantChecked(t *testing.T, tt *ui.Tester, s string, want bool) {
	t.Helper()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(time.Second)
	if got := tt.Checked(s); got != want {
		t.Errorf("%q 勾选态 = %v, 期望 %v", s, got, want)
	}
}

func panics(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	fn()
}

func render(view func()) { ui.Render(view, 500, 400, 1) }

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.FrameRequested() && !tt.Animating() {
		return
	}
	tt.Advance(2 * time.Second)
}

// moves reports whether the frame changes over d.
func moves(tt *ui.Tester, d time.Duration) bool {
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(d)
	return !bytes.Equal(a, tt.Image().Pix)
}

// baseline fills Recent with Warning, which agent never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

func near(a, b uint8) bool {
	d := int(a) - int(b)
	if d < 0 {
		d = -d
	}
	return d < 24
}

// at reports whether the pixel there is near c.
func at(tt *ui.Tester, x, y float32, c color.RGBA) bool {
	p := tt.Image().RGBAAt(int(x), int(y))
	return near(p.R, c.R) && near(p.G, c.G) && near(p.B, c.B)
}

func rgba(c style.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }

// orbInk samples the painted orb fill at the Voice level meter.
func orbInk(tt *ui.Tester) style.Color {
	r, ok := tt.Find("Voice level")
	if !ok {
		panic("voice orb missing")
	}
	p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	return style.RGB(p.R, p.G, p.B)
}

// sync waits one frame so external state read through onFrame can update the view.
func sync(tt *ui.Tester) { tt.Advance(16 * time.Millisecond) }

// quiet checks that the frames left no read, effect or write out of bounds.
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("effects that never run again: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("writes to signals not owned: %v", got)
	}
}
