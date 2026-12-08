package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboOptions word the counter; Times takes the count.
type ComboOptions struct{ Label, Times, Best, Lost string }

// Combo shows a bouncing count; losing it shows a note.
func Combo(count *int, o ComboOptions) ui.Element {
	c := ui.Current()
	if count == nil {
		panic(fmt.Sprintf("game: Combo %q needs a count", o.Label))
	}
	if *count < 0 {
		panic(fmt.Sprintf("game: Combo %q count %d is negative", o.Label, *count))
	}
	def(&o.Label, "Combo")
	def(&o.Times, "×%d")
	def(&o.Best, "Best %d")
	def(&o.Lost, "Combo lost")
	t := ui.Untrack(c.Theme)
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleStatus).Label(o.Label)
	// 组合数归宿主：信号跟着指针变，连击与"最高"都从信号的上一帧算。
	cnt := hostLive(func() int { return *count })
	best := ui.NewSignal(*count)
	bump := ui.NewSignal(time.Time{})
	lost := ui.NewSignal(time.Time{})
	gen := ui.NewSignal(0)
	redraw := func() { gen.Set(gen.Peek() + 1) }
	// A lost combo pushes the note off center and springs it back.
	shake := ui.NewAnimated(0, ui.Bouncy)
	// 涨一拍就弹一下，掉到零就摆出掉连击的提示：只在数变了的时候动手。
	ui.Watch(cnt.Get, func(v, was int) {
		if v < 0 {
			panic(fmt.Sprintf("game: Combo %q count %d is negative", o.Label, v))
		}
		switch {
		case v > was:
			bump.Set(c.Now())
			best.Set(max(best.Peek(), v))
		case v == 0 && was > 0:
			lost.Set(c.Now())
			shake.Play([]ui.Keyframe{{Value: 0}, {At: 80 * time.Millisecond, Value: t.Space(2)}, {At: 400 * time.Millisecond, Value: 0, Ease: ui.EaseInOut}})
		}
		redraw()
	})
	// The bump and the note each ask for a frame when their time is up.
	ui.Effect(func() {
		gen.Get()
		if d := c.Now().Sub(bump.Get()); d < 120*time.Millisecond {
			ui.OnCleanup(c.After(120*time.Millisecond-d, redraw))
		}
		if l := lost.Get(); !l.IsZero() && cnt.Peek() == 0 {
			if d := c.Now().Sub(l); d < 1500*time.Millisecond {
				ui.OnCleanup(c.After(1500*time.Millisecond-d, redraw))
			}
		}
	})
	// The number pops while its bump lasts and settles back on its own.
	pop := ui.AnimateTo(func() float32 {
		gen.Get()
		return 1 + 0.3*unit(c.Now().Sub(bump.Get()) < 120*time.Millisecond)
	}, ui.Bouncy)
	shown := ui.AnimateTo(func() float32 {
		gen.Get()
		return unit(cnt.Peek() == 0 && !lost.Get().IsZero() && c.Now().Sub(lost.Get()) < 1500*time.Millisecond)
	}, ui.Smooth)
	root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			count := cnt.Peek()
			ink := style.Palette.Accent
			switch {
			case count >= 10:
				ink = style.Palette.Danger
			case count >= 5:
				ink = style.Palette.Warning
			}
			mark := "zap"
			if count >= 10 {
				mark = "flame"
			}
			kit.Arrive(tile(mark, ink, t.Space(12)), style.Transform{Scale: 0.6, Rotate: -20}, 0).Key(mark)
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				kit.Muted(o.Label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold))
				n := kit.Numeric(fmt.Sprintf(o.Times, count)).Style(style.FontSize(t.Rem(2)), style.FontWeight(style.Bold), style.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				n.Style(style.ScaleX(pop.Get), style.ScaleY(pop.Get)).Style(style.TextColor(ink))
			})
			ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
				kit.Chip(fmt.Sprintf(o.Best, best.Peek()), style.Palette.Warning)
				note := kit.Chip(o.Lost, style.Palette.Danger)
				note.Style(style.Dynamic(func() style.Attr { return style.Translate(shake.Get(), 0) })).Style(style.Opacity(shown.Get))
			})
		})
	})
	return root
}
