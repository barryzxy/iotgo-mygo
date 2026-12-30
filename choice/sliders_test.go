package choice

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestValueSliderTicksOnRelease(t *testing.T) {
	v := 20.0
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(40)).Children(func() {
			ValueSlider("Volume", &v, 0, 100, ValueSliderOptions{}).Style(style.Width(220))
		})
	}, 320, 140)
	tt.Frame()
	r := find(t, tt, "Volume")
	before := baseline()
	y := r.Y + r.H/2
	pressAt(tt, r.X+r.W*0.2, y)
	moveAt(tt, r.X+r.W*0.5, y)
	moveAt(tt, r.X+r.W*0.8, y)
	if v < 70 || v > 90 {
		t.Fatalf("value %v after drag", v)
	}
	if !tt.HasText(fmt.Sprintf("%.0f", v)) {
		t.Errorf("bubble lacks the value: %q", tt.Texts())
	}
	cues(t, before)
	moveAt(tt, r.X+r.W+60, y+50)
	moveAt(tt, r.X+r.W*0.8, y)
	moveAt(tt, r.X+r.W+60, y+50)
	if v != 100 {
		t.Errorf("drag past the end gave %v", v)
	}
	cues(t, before)
	releaseAt(tt, r.X+r.W+60, y+50)
	cues(t, before, sound.Tick)
	tt.Key(0, ui.KeyLeft)
	cues(t, before, sound.Tick, sound.Tick)
	settles(t, tt, "ValueSlider bubble")
	// The app's own write has to move the knob, not just the sound.
	a := hush(t, tt)
	v = 25
	moved(t, tt, a)
	quiet(t, tt)
}

// 气泡挂在旋钮上，而旋钮只有 Space(5) 宽。不给气泡一个按内容算的宽度，
// 它自己的左右内衬就把文字挤成零：黑块照画，数字没了——拖动时看不见读数。
func TestValueSliderBubbleShowsDigits(t *testing.T) {
	v := 100.0
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(40)).Children(func() {
			ValueSlider("Volume", &v, 0, 100, ValueSliderOptions{Format: "%.0f%%"}).Style(style.Width(220))
		})
	}, 320, 140)
	tt.Frame()
	if err := tt.Hover("Volume"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	r := find(t, tt, "100%")
	img := tt.Image()
	y := int(r.Y + r.H/2)
	// 只数被黑夹住的那一段白：气泡外头本来就是页面底色，算不得数字。
	left, right, lit := -1, -1, 0
	for x := int(r.X) - 6; x <= int(r.X+r.W)+6; x++ {
		p := img.RGBAAt(x, y)
		if p.R < 40 && p.G < 40 && p.B < 40 {
			if left < 0 {
				left = x
			}
			right = x
		}
	}
	for x := left + 1; x < right; x++ {
		if p := img.RGBAAt(x, y); p.R > 200 && p.G > 200 && p.B > 200 {
			lit++
		}
	}
	if lit == 0 {
		t.Errorf("bubble paints no digits between %v and %v: only the dark box shows", left, right)
	}
	quiet(t, tt)
}

// 滑条只在人真的动了它的时候响。回归的是史密斯图右栏那颗缩放：宿主连着端口时每半秒
// 推一格 rev 整页重来，ui.Watch 的第一趟 apply 把 prev 给成零值，读数 40 于是每轮都
// 被当成「从 0 跳过来」，两条 watch 各响一声，没人碰它 tick 却个不停。
func TestValueSliderStaysQuietOnRebuild(t *testing.T) {
	v := 40.0
	rev := ui.NewSignal(0)
	before := baseline()
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(40)).Children(func() {
			ui.DynamicOn(rev.Get, func(int) {
				ValueSlider("Zoom", &v, 0, 100, ValueSliderOptions{}).Key("zoom").Style(style.Width(220))
			})
		})
	}, 320, 140)
	tt.Frame()
	cues(t, before)
	for i := 1; i <= 3; i++ {
		rev.Set(i)
		tt.Frame()
	}
	cues(t, before)
	if !tt.HasText("40") {
		t.Errorf("rebuilding dropped the reading: %q", tt.Texts())
	}
	// 手真的拖动一格，那一声还得照响。
	r := find(t, tt, "Zoom")
	pressAt(tt, r.X+r.W*0.2, r.Y+r.H/2)
	moveAt(tt, r.X+r.W*0.7, r.Y+r.H/2)
	cues(t, before)
	releaseAt(tt, r.X+r.W*0.7, r.Y+r.H/2)
	cues(t, before, sound.Tick)
	settles(t, tt, "ValueSlider bubble")
	quiet(t, tt)
}

func TestSliderArgs(t *testing.T) {
	v, w, half, fifth := 0.0, 1.0, 0.5, 0.2
	seven, four := 0.7, 0.4
	near := seven - four
	inf := math.Inf(1)
	for name, fn := range map[string]func(){
		"ValueSlider step":    func() { ValueSlider("x", &v, 0, 1, ValueSliderOptions{Step: inf}) },
		"ValueSlider bounds":  func() { ValueSlider("x", &v, -inf, 1, ValueSliderOptions{}) },
		"VerticalSlider step": func() { VerticalSlider("x", &v, 0, 1, VerticalSliderOptions{Step: math.NaN()}) },
		"VerticalSlider size": func() { VerticalSlider("x", &v, 0, 1, VerticalSliderOptions{Height: -4}) },
		"RangeSlider step":    func() { RangeSlider("x", &v, &w, 0, 1, inf, RangeSliderOptions{}) },
		"RangeSlider bounds":  func() { RangeSlider("x", &v, &w, 0, inf, 1, RangeSliderOptions{}) },
		"RangeSlider grid":    func() { RangeSlider("x", &v, &half, 0, 1, 0.3, RangeSliderOptions{}) },
		"RangeSlider float":   func() { RangeSlider("x", &fifth, &near, 0, 1, 0.1, RangeSliderOptions{}) },
	} {
		panics(t, name, func() { ui.Render(fn, 100, 100, 1.0) })
	}
}

func TestVerticalSlider(t *testing.T) {
	v := 0.0
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			VerticalSlider("Level", &v, 0, 10, VerticalSliderOptions{Step: 1})
		})
	}, 200, 240)
	tt.Frame()
	r := find(t, tt, "Level")
	if r.H != 160 {
		t.Fatalf("height %v, want 160", r.H)
	}
	th := *ui.LightTheme()
	th.Spacing = 5
	if h := heightWith(t, &th); h != 200 {
		t.Errorf("roomy height %v, want 200", h)
	}
	before := baseline()
	pressAt(tt, r.X+r.W/2, r.Y+r.H-10)
	moveAt(tt, r.X+r.W/2, r.Y+r.H/2)
	releaseAt(tt, r.X+r.W/2, r.Y+r.H/2)
	if v != 5 {
		t.Errorf("value %v, want 5 at the middle", v)
	}
	cues(t, before, sound.Tick)
	settles(t, tt, "VerticalSlider knob")
	quiet(t, tt)
}

func TestTickSlider(t *testing.T) {
	v := 0.0
	changes := 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			StepSlider("Size", &v, 0, 4, 1, StepSliderOptions{Labels: []string{"XS", "S", "M", "L", "XL"}}).OnChange(func() { changes++ })
		})
	}, 360, 160)
	for _, s := range []string{"XS", "S", "M", "L", "XL"} {
		find(t, tt, s)
	}
	before := baseline()
	m := find(t, tt, "M")
	clickAt(tt, m.X+m.W/2, m.Y-22)
	if v != 2 || changes != 1 {
		t.Fatalf("value %v changes %d, want 2 and 1", v, changes)
	}
	tt.Key(0, ui.KeyRight)
	if v != 3 {
		t.Errorf("arrow gave %v, want 3", v)
	}
	cues(t, before, sound.Tick, sound.Tick)
	settles(t, tt, "StepSlider label")
	panics(t, "infinite step", func() {
		ui.Render(func() { StepSlider("x", &v, 0, 1, math.Inf(1), StepSliderOptions{}) }, 100, 100, 1)
	})
	panics(t, "uneven step", func() {
		ui.Render(func() { StepSlider("x", &v, 0, 1, 0.3, StepSliderOptions{}) }, 100, 100, 1)
	})
	quiet(t, tt)
}

// 刻度文字挂在 Width(0) 的 spot 上，跟 ValueSlider 的气泡是同一件事：不给它一个
// 按内容算的宽度，五格刻度就只剩五道短线——find 报得出位置，屏幕上却一个字也没有。
func TestStepSliderShowsLabels(t *testing.T) {
	v := 2.0
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			StepSlider("Size", &v, 0, 4, 1, StepSliderOptions{Labels: []string{"XS", "S", "M", "L", "XL"}})
		})
	}, 360, 160)
	tt.Frame()
	img := tt.Image()
	for _, name := range []string{"XS", "M", "XL"} {
		r := find(t, tt, name)
		if r.W <= 0 {
			t.Errorf("label %q is %v wide: the spot is Width(0), and the text shrinks with it", name, r.W)
			continue
		}
		// 参照取页面底色：把 spot 那一片跟底色的差当作「这里画了字」。
		ref := img.RGBAAt(3, int(r.Y+r.H/2))
		lit := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				p := img.RGBAAt(x, y)
				if d(p.R, ref.R) > 40 || d(p.G, ref.G) > 40 || d(p.B, ref.B) > 40 {
					lit++
				}
			}
		}
		if lit == 0 {
			t.Errorf("label %q paints nothing within %v: only the tick mark shows", name, r)
		}
	}
	quiet(t, tt)
}

func d(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestRangeSlider(t *testing.T) {
	low, high := 20.0, 80.0
	changes := 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			RangeSlider("Price", &low, &high, 0, 100, 10, RangeSliderOptions{Format: "$%.0f"}).OnChange(func() { changes++ })
		})
	}, 360, 120)
	find(t, tt, "$20")
	find(t, tt, "$80")
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low != 30 || changes != 1 {
		t.Fatalf("low %v changes %d", low, changes)
	}
	cues(t, before, sound.Tick)
	settles(t, tt, "RangeSlider digits")
	find(t, tt, "$30")
	panics(t, "crossed values", func() {
		h := 10.0
		ui.Render(func() { RangeSlider("x", &high, &h, 0, 100, 1, RangeSliderOptions{}) }, 100, 100, 1)
	})
	quiet(t, tt)
}

// heightWith 读一扇定了主题的窗里竖直推子的落定高度：把 t 传进来才能走 uitest.Open，
// 「换一档密度就整扇重建」那件事只在收尾断言跟得上的前提下才成立。
func heightWith(t *testing.T, th *ui.Theme) float32 {
	v := 0.0
	tt := uitest.Open(t, func() {
		c := ui.Current()
		c.SetTheme(th)
		ui.Column().Children(func() {
			VerticalSlider("Level", &v, 0, 1, VerticalSliderOptions{})
		})
	}, 200, 400)
	tt.Frame()
	if r, ok := tt.Find("Level"); ok {
		return r.H
	}
	return 0
}

func TestRangeSliderKnobsMeet(t *testing.T) {
	low, high := 20.0, 30.0
	tt := uitest.Open(t, func() {
		RangeSlider("Price", &low, &high, 0, 95, 10, RangeSliderOptions{})
	}, 360, 120)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if low != 30 || high != 90 {
		t.Errorf("low %v high %v, want 30 and 90", low, high)
	}
	quiet(t, tt)
}

func TestRangeSliderFineStep(t *testing.T) {
	low, high := 10000.0, 10001.0
	tt := uitest.Open(t, func() {
		RangeSlider("Fine", &low, &high, 10000, 10001, 0.0001, RangeSliderOptions{Format: "%.4f"})
	}, 360, 120)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if low != 10000.0002 {
		t.Errorf("low %v, want 10000.0002", low)
	}
	quiet(t, tt)
}

func TestRangeSliderNeverCrosses(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	keys := []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyTab}
	for _, g := range [][3]float64{{0, 1, 0.1}, {0.3, 2.05, 0.25}, {-2.5, 40, 7.5}, {10000, 10001, 0.0001}} {
		lo, hi, step := g[0], g[1], g[2]
		low, high := lo, lo+step
		tt := uitest.Open(t, func() { RangeSlider("R", &low, &high, lo, hi, step, RangeSliderOptions{}) }, 360, 120)
		tt.Key(0, ui.KeyTab)
		for range 300 {
			tt.Key(0, keys[rng.IntN(len(keys))])
			if low > high || !onStep(low, lo, step) || !onStep(high, lo, step) {
				t.Fatalf("grid %v: low %v high %v", g, low, high)
			}
		}
	}
}
