package button

import (
	"image/color"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// nigh reports two pixels within four levels of each other.
func nigh(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { return x-y < 4 || y-x < 4 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

// TestButtonClicks drives every variant through the single entry.
func TestButtonClicks(t *testing.T) {
	cases := []struct {
		name string
		give ButtonVariant
		cue  sound.Cue
	}{
		{"solid", ButtonSolid, sound.Tap},
		{"ghost", ButtonGhost, sound.Tap},
		{"outline", ButtonOutline, sound.Tap},
		{"soft", ButtonSoft, sound.Tap},
		{"text", ButtonText, sound.Tap},
		{"destructive", ButtonDestructive, sound.Delete},
		{"quiet", ButtonQuiet, sound.Tap},
	}
	for _, tc := range cases {
		clicks := 0
		tt := uitest.Open(t, func() {
			kit.Click(Button("Go", ButtonOptions{Variant: tc.give}), tc.cue, func() {
				clicks++
			})
		}, 300, 200)
		before := baseline()
		if err := tt.Click("Go"); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if clicks != 1 || !appended(before, tc.cue) {
			t.Errorf("%s: clicks %d, cues %v", tc.name, clicks, sound.Recent())
		}
	}
}

// TestButtonShapes checks stretch, tight padding and blocked clicks.
func TestButtonShapes(t *testing.T) {
	labels := map[string]string{
		"plain": "Continue", "dense": "Dense", "full": "Full width", "icon": "With icon",
	}
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			Button("Continue", ButtonOptions{})
			Button("Dense", ButtonOptions{Dense: true})
			Button("Full width", ButtonOptions{Full: true})
			Button("With icon", ButtonOptions{Icon: "save"})
		})
	}, 300, 200)
	tt.Frame()
	widths := map[string]float32{}
	for key, label := range labels {
		widths[key] = find(t, tt, label).W
	}
	if widths["dense"] >= widths["plain"] {
		t.Errorf("dense %v is not tighter than plain %v", widths["dense"], widths["plain"])
	}
	if widths["full"] < widths["plain"] {
		t.Errorf("full %v did not stretch past plain %v", widths["full"], widths["plain"])
	}
	if widths["icon"] <= widths["plain"] {
		t.Errorf("icon %v did not widen plain %v", widths["icon"], widths["plain"])
	}
	panics(t, "unknown icon", func() {
		ui.Render(func() { Button("Go", ButtonOptions{Icon: "not-a-glyph"}) }, 200, 100, 1)
	})
	quiet(t, tt)
}

// TestButtonBusySwallows checks the spinner eats clicks and stops.
func TestButtonBusySwallows(t *testing.T) {
	busy := ui.NewSignal(true)
	clicks := 0
	tt := uitest.Open(t, func() {
		kit.Click(Button("Save", ButtonOptions{Busy: busy}), sound.Tap, func() {
			clicks++
		})
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 0 || !appended(before) {
		t.Errorf("busy clicked %d, cues %v", clicks, sound.Recent())
	}
	if !tt.FrameRequested() {
		t.Error("busy runs no spinner")
	}
	busy.Set(false)
	tt.Frame()
	settles(t, tt, "busy off")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("idle clicks %d", clicks)
	}
	quiet(t, tt)
}

// TestIconButtonFlatHovers proves the flat state draws hover itself.
func TestIconButtonFlatHovers(t *testing.T) {
	tt := uitest.Open(t, func() {
		IconButton("Edit", "pencil", IconButtonOptions{Flat: true, Size: 28})
	}, 200, 160)
	tt.Frame()
	tt.Frame()
	r := find(t, tt, "Edit")
	if r.W != 28 || r.H != 28 {
		t.Errorf("Size 28 measured %v", r)
	}
	// 图标规范红线 1：没有无障碍名的 icon-only 按钮当场就炸，不能静默画一个哑图标。
	panics(t, "icon button without label", func() {
		ui.Render(func() { IconButton("", "pencil", IconButtonOptions{Flat: true}) }, 60, 60, 1)
	})
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	idle := tt.Image().RGBAAt(x, y)
	moveXY(tt, float32(x), float32(y))
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if nigh(tt.Image().RGBAAt(x, y), idle) {
		t.Error("flat hover painted nothing")
	}
	for range 3 {
		moveXY(tt, float32(x), float32(y))
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		moveXY(tt, 150, 130)
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !nigh(tt.Image().RGBAAt(x, y), idle) {
		t.Error("flat stayed warm after leaving")
	}
	quiet(t, tt)
}

// TestIconButtonActive tints the chosen square.
func TestIconButtonActive(t *testing.T) {
	active := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		IconButton("Bold", "bold", IconButtonOptions{Flat: true, Active: active})
	}, 200, 160)
	r := find(t, tt, "Bold")
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	rest := tt.Image().RGBAAt(x, y)
	active.Set(true)
	tt.Frame()
	settles(t, tt, "active square")
	if tt.Image().RGBAAt(x, y) == rest {
		t.Error("active changed nothing")
	}
	quiet(t, tt)
}

// TestButtonKeysKeepsTheBareKeyOnTheFace checks a key without modifiers rides the
// button's top-left corner without touching the word: recording a key must not move
// the label, and the badge must not write over it.
func TestButtonKeysKeepsTheBareKeyOnTheFace(t *testing.T) {
	// 留出上沿的余地：出框的浮动元素会被布局翻到对面去，那不是这里要问的。
	shoot := func(keys string) (word, caps ui.Rect) {
		tt := uitest.Open(t, func() {
			ui.Column().Style(s.Padding(30, 30)).Children(func() {
				Button("Save", ButtonOptions{Keys: keys})
			})
		}, 300, 200)
		tt.Frame()
		word, _ = tt.Find("Save")
		caps, _ = tt.Find("F1")
		return
	}
	plainBtn, _ := shoot("")
	btn, caps := shoot("f1")
	if caps == (ui.Rect{}) {
		t.Fatal("the bare key never showed")
	}
	if btn != plainBtn {
		t.Errorf("recording the key changed the button's box from %v to %v, which moves the label", plainBtn, btn)
	}
	// 角标整颗在脸里，角对角落在左上：它出不了框，标签也就不会被它压住。
	if caps.X < btn.X || caps.Y < btn.Y {
		t.Errorf("the badge at %v sticks out of the button at %v", caps, btn)
	}
	if dx, dy := caps.X-btn.X, caps.Y-btn.Y; dx > 6 || dy > 6 {
		t.Errorf("the badge sits %.1f, %.1f DIP inside the corner instead of on it", dx, dy)
	}
	// 脸上的键帽是画给眼睛的。按钮在无障碍树里是一个叶子，键帽不成节点，所以按钮
	// 自己得把它说出去，否则读屏的人只听到「Save」，不知道这个键本来就能按。
	tt := uitest.Open(t, func() {
		Button("Save", ButtonOptions{Keys: "f1"})
	}, 300, 200)
	tt.Frame()
	info, ok := tt.AccessNamed("Save")
	if !ok {
		t.Fatalf("the button lost its accessible name: %v", tt.Texts())
	}
	if info.Description != "Save (F1)" {
		t.Errorf("the button describes itself as %q, which does not carry the key", info.Description)
	}
	quiet(t, tt)
}

// TestButtonKeysMoveAChordOffTheFace: 组合键撑不进按钮的脸，未揭示时框内没有它，
// 按住揭示键才浮到按钮下方。
func TestButtonKeysMoveAChordOffTheFace(t *testing.T) {
	tt := uitest.Open(t, func() {
		Button("Save", ButtonOptions{Keys: "mod+shift+o"})
	}, 300, 200)
	tt.Frame()
	if _, ok := tt.Find("Ctrl"); ok {
		t.Fatal("a chord crowded the button's face")
	}
	btn := find(t, tt, "Save")
	tt.HoldModifiers(ui.Alt)
	tt.Frame()
	caps, ok := tt.Find("Ctrl")
	if !ok {
		t.Fatalf("holding the reveal key drew nothing: %v", tt.Texts())
	}
	if caps.Y < btn.Y+btn.H {
		t.Errorf("the float landed at %v, on top of the button at %v", caps, btn)
	}
	quiet(t, tt)
}

// TestBusyButtonDropsItsKeycap keeps the spinner alone on the face: the keycap
// would push the button wider mid-load, which is the one moment its size must not
// change on its own.
func TestBusyButtonDropsItsKeycap(t *testing.T) {
	busy := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		Button("Save", ButtonOptions{Keys: "f1", Busy: busy})
	}, 300, 200)
	tt.Frame()
	if _, ok := tt.Find("F1"); !ok {
		t.Fatal("the idle button lost its keycap")
	}
	busy.Set(true)
	tt.Frame()
	if _, ok := tt.Find("F1"); ok {
		t.Fatal("the spinner and the keycap both claim the face")
	}
	quiet(t, tt)
}

// TestIconButtonKeysKeepTheSquare is the icon button half of the split:
// its face belongs to the glyph, so no key shape may widen the square
// a toolbar row of them is measured against (32 DIP). A chord still has
// to be findable, so it floats out while the reveal key is held.
func TestIconButtonKeysKeepTheSquare(t *testing.T) {
	plainTT := uitest.Open(t, func() {
		IconButton("Save", "save", IconButtonOptions{})
	}, 200, 160)
	plainTT.Frame()
	plain := find(t, plainTT, "Save")
	for _, give := range []string{"mod+k", "f1"} {
		tt := uitest.Open(t, func() {
			IconButton("Save", "save", IconButtonOptions{Keys: give})
		}, 200, 160)
		tt.Frame()
		said := find(t, tt, "Save")
		if said.W != plain.W || said.H != plain.H {
			t.Errorf("%s changed the square from %v to %v", give, plain, said)
		}
		if _, ok := tt.Find("Ctrl"); ok {
			t.Errorf("%s drew modifier caps inside the square", give)
		}
		if _, ok := tt.Find("F1"); ok {
			t.Errorf("%s drew a bare cap inside the square", give)
		}
	}
	tt := uitest.Open(t, func() {
		IconButton("Save", "save", IconButtonOptions{Keys: "mod+k"})
	}, 200, 160)
	tt.Frame()
	square := find(t, tt, "Save")
	tt.HoldModifiers(ui.Alt)
	tt.Frame()
	caps, ok := tt.Find("Ctrl")
	if !ok {
		t.Fatalf("holding the reveal key drew nothing: %v", tt.Texts())
	}
	if caps.Y < square.Y+square.H {
		t.Errorf("the float landed at %v, on top of the square at %v", caps, square)
	}
	quiet(t, plainTT)
	quiet(t, tt)
}

// 窗口失焦时实心按钮的脸得仍是强调色。回归现场：应用刚打开、一下都没点的时候，
// 主按钮、开关、页签选中态与 rail 图标全是一片灰——MyGo 的基色主题把 InactiveAccent
// 定成 #71717a，窗口不是活动窗口时引擎按褪过的这一份绘制，挑好的主题色要等点一下才
// 现身。theme.For 把失焦那一支钉成当前强调色，这里守住画布上那一格。
func TestSolidButtonKeepsAccentWhileWindowInactive(t *testing.T) {
	accent := s.Hex("#2563eb")
	tt := uitest.Open(t, func() {
		// 装主题归宿主，tester 里这一句就是把宿主代劳了（与 theme 包同一口径）。
		theme.Apply(theme.Options{Accent: &accent})
		Button("Go", ButtonOptions{Variant: ButtonSolid})
	}, 300, 200)
	tt.Frame()
	r := find(t, tt, "Go")
	x, y := int(r.X+5), int(r.Y+r.H/2) // 取脸左侧那道内衬里的点，别压在字上
	lit := tt.Image().RGBAAt(x, y)
	if lit.R >= lit.G || lit.G >= lit.B {
		t.Fatalf("活动时的脸就不是那支蓝：%v", lit)
	}
	tt.SetWindowActive(false)
	tt.Frame()
	settles(t, tt, "drawn inactive") // 脸的颜色是 Animate 过的，不等它走完只能看到第一帧
	if off := tt.Image().RGBAAt(x, y); !nigh(off, lit) {
		t.Fatalf("窗口失焦后脸从 %v 褪成 %v，主题色得留着", lit, off)
	}
	quiet(t, tt)
}
