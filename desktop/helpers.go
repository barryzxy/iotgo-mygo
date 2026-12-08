// Package desktop holds desktop shell and window components.
package desktop

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// theme reads the window's theme once, as a view is made.
//
// 1.0 的 theme(c) 是一次受跟踪的窗口读取；视图体只跑一遍，在这样的地方读会
// 留下一份不会跟随的信号依赖（Tester.Untracked 与 mygo vet 都会报）。组件要
// 的是「装配这一帧的主题」这个快照，所以一律经 Untrack 读。
func theme() *ui.Theme {
	c := ui.Current()
	return ui.Untrack(c.Theme)
}

// card is the shared arriving card surface.
func card() ui.Element {
	t := theme()
	return kit.Arrive(ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: t.
		Text.Alpha(0.06)})), style.Transform{Y: t.Space(2)}, 0)
}

// window is a floating window surface that settles in.
func window() ui.Element {
	t := theme()
	return kit.Arrive(ui.Column().Style(style.Width(style.Fill), style.Overflow(style.Clip), style.Radius(t.Radius*2), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Background), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})), style.Transform{Scale: 0.97}, 0)
}

// titleBar is a window bar: lights, title, tail.
func titleBar(title string, active bool, tail func()) {
	t := theme()
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2.5), t.Space(3)), style.Background(t.
		SurfaceHover), style.BorderColor(t.
		Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		lights(active)
		ink := t.TextMuted
		if active {
			ink = t.Text
		}
		ui.Text(title).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.TextColor(ink), style.Grow(1), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
		ui.Row().Style(style.Width(t.Space(13)), style.NoShrink(true), style.Justify(style.End)).Children(func() {
			if tail != nil {
				tail()
			}
		})
	})
}

// lights are a window's three dots, grey when inactive.
func lights(active bool) {
	t := theme()
	ui.Row().Style(style.Width(t.Space(13)), style.NoShrink(true), style.Gap(t.Space(1.5))).Children(func() {
		for _, ink := range [3]style.Color{t.Danger, t.Warning, t.Success} {
			if !active {
				ink = t.Border
			}
			ui.Box().Style(style.Width(t.Space(3)), style.Height(t.Space(3))).Style(style.Radius(999), style.Background(ink))
		}
	})
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	t := theme()
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("desktop: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// avatar is a photo or initials circle units wide.
func avatar(name string, photo *ui.Bitmap, units float32) ui.Element {
	t := theme()
	return display.Avatar(name, photo).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// share checks a 0 to 1 level.
func share(component, label string, v float32) {
	if math.IsNaN(float64(v)) || v < 0 || v > 1 {
		panic(fmt.Sprintf("desktop: %s %q needs a level 0 to 1, got %v", component, label, v))
	}
}

// clock is the time, set again at each whole minute.
//
// 视图只装配一次，所以钟面不能读一次 now 就完事：文本绑到这个信号上，每到整分
// 由 c.After 重设一次，屏幕上的时间才跟着走。卸载后回调不再写，免得写一个已经
// 清掉的信号。
func clock() *ui.Signal[time.Time] {
	c := ui.Current()
	now := c.Now()
	at := ui.NewSignal(now)
	alive := true
	ui.OnCleanup(func() { alive = false })
	var tick func()
	tick = func() {
		if !alive {
			return
		}
		now := c.Now()
		at.Set(now)
		c.After(now.Truncate(time.Minute).Add(time.Minute).Sub(now), tick)
	}
	c.After(now.Truncate(time.Minute).Add(time.Minute).Sub(now), tick)
	return at
}

// tick returns the time a binding draws formated, following clock.
func tick(at *ui.Signal[time.Time], layout string) func() string {
	return func() string { return at.Get().Format(layout) }
}

// bind mirrors a value a control edits into the caller's field.
func bind[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("desktop: nil state")
	}
	sig := ui.NewSignal(*p)
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	return sig
}

// host mirrors a field either side writes: the widget's change lands in the
// pointer, and a value the app set from the outside reaches the view a tick
// later. A view is assembled once in 1.0, so nothing else would carry that
// write across.
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("desktop: nil state")
	}
	c := ui.Current()
	sig := ui.NewSignal(*p)
	last, alive := *p, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	var poll func()
	poll = func() {
		if !alive {
			return
		}
		if v := *p; v != last && v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}
