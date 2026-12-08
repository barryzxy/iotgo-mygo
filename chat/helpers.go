// Package chat holds message bubbles, lists and composers.
package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Message is one line of a conversation.
type Message struct {
	Sender, Text string
	Mine         bool
	At           time.Time
}

// sprintf writes a formatted string.
func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// repaintOn redraws el while any of xs moves. 1.0 的 Draw 不跟信号：绘制里读一次
// 补间值不会把元素标脏，外面把值改了画面就停在旧的一格。effect 盯着这些值，
// 动一下就重画一次。
func repaintOn(el ui.Element, xs ...*ui.Animated) {
	ui.Effect(func() {
		for _, x := range xs {
			_ = x.Get()
		}
		el.Repaint()
	})
}

// host mirrors a field the app writes, so bindings and draws read it: 1.0 的
// 绑定要读得到变化，宿主字段换了值得推进信号，视图才跟着走。
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("chat: nil state")
	}
	c := ui.Current()
	sig := ui.NewSignal(*p)
	last := *p
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	var poll func()
	poll = func() {
		if v := *p; v != last && v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// finite reports whether v is a usable size.
func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// size panics on a bad size; zero becomes d.
func size(component string, v *float32, d float32) {
	if *v < 0 || !finite(*v) {
		panic(fmt.Sprintf("chat: %s sizes must be finite and not negative", component))
	}
	if *v == 0 {
		*v = d
	}
}

// messages panics on one lacking sender, text or time.
func messages(component string, list []Message) {
	for _, m := range list {
		if m.Sender == "" || m.Text == "" || m.At.IsZero() {
			panic(fmt.Sprintf("chat: %s messages need a sender, text and a time", component))
		}
	}
}

// shell is a bubble surface, accent for mine.
func shell(mine bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	r := t.Radius * 2
	b := ui.Column().Style(style.MaxWidth(t.Space(80)), style.Padding(t.Space(2), t.Space(3)), style.Radius(r), style.Gap(t.Space(1)))
	if mine {
		return b.Style(style.AlignSelf(style.End)).Style(style.Background(style.Palette.Accent)).Style(style.TextColor(style.Palette.AccentText))
	}
	return b.Style(style.AlignSelf(style.Start)).Style(style.Background(style.Palette.Surface)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
}

// clock writes d as m:ss.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// when writes a time as a short local clock.
func when(at time.Time) string {
	c := ui.Current()
	region := ui.Untrack(c.Region).Peek()
	return i18n.FormatDate(region.FormatLocale(c.Locale()), at, i18n.DateOptions{Time: i18n.ShortStyle})
}

// round is an icon button; the caller plays its cue.
func round(name, glyph string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}
