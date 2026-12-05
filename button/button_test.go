package button

import (
	"image/color"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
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
		tt := ui.NewTester(func(c *ui.Context) {
			if Button(c, "Go", ButtonOptions{Variant: tc.give}).Clicked() {
				clicks++
			}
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
	widths := map[string]float32{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(240).Children(func() {
			widths["plain"] = Button(c, "Continue", ButtonOptions{}).LayoutBounds().W
			widths["dense"] = Button(c, "Continue", ButtonOptions{Dense: true}).LayoutBounds().W
			widths["full"] = Button(c, "Continue", ButtonOptions{Full: true}).LayoutBounds().W
			widths["icon"] = Button(c, "Continue", ButtonOptions{Icon: "save"}).LayoutBounds().W
		})
	}, 300, 200)
	tt.Frame()
	tt.Frame()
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
		ui.Render(func(c *ui.Context) { Button(c, "Go", ButtonOptions{Icon: "not-a-glyph"}) }, 200, 100, 1)
	})
}

// TestButtonBusySwallows checks the spinner eats clicks and stops.
func TestButtonBusySwallows(t *testing.T) {
	busy, clicks := true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		if Button(c, "Save", ButtonOptions{Busy: busy}).Clicked() {
			clicks++
		}
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 0 || !appended(before) {
		t.Errorf("busy clicked %d, cues %v", clicks, sound.Recent())
	}
	if !tt.FramePending() {
		t.Error("busy runs no spinner")
	}
	busy = false
	tt.Frame()
	settles(t, tt, "busy off")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("idle clicks %d", clicks)
	}
}

// TestIconButtonFlatHovers proves the flat state draws hover itself.
func TestIconButtonFlatHovers(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		IconButton(c, "Edit", "pencil", IconButtonOptions{Flat: true, Size: 28})
	}, 200, 160)
	tt.Frame()
	tt.Frame()
	r := find(t, tt, "Edit")
	if r.W != 28 || r.H != 28 {
		t.Errorf("Size 28 measured %v", r)
	}
	// 图标规范红线 1：没有无障碍名的 icon-only 按钮当场就炸，不能静默画一个哑图标。
	panics(t, "icon button without label", func() {
		ui.Render(func(c *ui.Context) { IconButton(c, "", "pencil", IconButtonOptions{Flat: true}) }, 60, 60, 1)
	})
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	idle := tt.Image().RGBAAt(x, y)
	tt.Move(float32(x), float32(y))
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if nigh(tt.Image().RGBAAt(x, y), idle) {
		t.Error("flat hover painted nothing")
	}
	for range 3 {
		tt.Move(float32(x), float32(y))
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		tt.Move(150, 130)
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !nigh(tt.Image().RGBAAt(x, y), idle) {
		t.Error("flat stayed warm after leaving")
	}
}

// TestIconButtonActive tints the chosen square.
func TestIconButtonActive(t *testing.T) {
	active := false
	tt := ui.NewTester(func(c *ui.Context) {
		IconButton(c, "Bold", "bold", IconButtonOptions{Flat: true, Active: active})
	}, 200, 160)
	r := find(t, tt, "Bold")
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	rest := tt.Image().RGBAAt(x, y)
	active = true
	tt.Frame()
	settles(t, tt, "active square")
	if tt.Image().RGBAAt(x, y) == rest {
		t.Error("active changed nothing")
	}
}
