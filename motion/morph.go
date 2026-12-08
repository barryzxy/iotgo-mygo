package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Morph springs between a dot and a card on click.
func Morph(label string, open *bool, content func()) ui.Element {
	c := ui.Current()
	if label == "" || open == nil || content == nil {
		panic("motion: Morph needs a label, an open pointer and content")
	}
	t := ui.Untrack(c.Theme)
	show := ui.NewSignal(*open)
	ui.Watch(show.Get, func(v, _ bool) { *open = v })
	page := ui.NewSignal(unitInt(*open))
	ui.Watch(show.Get, func(v, _ bool) { page.Set(unitInt(v)) })
	a := ui.Bouncy
	w := ui.AnimateTo(func() float32 {
		if show.Get() {
			return t.Space(60)
		}
		return t.Space(12)
	}, a)
	h := ui.AnimateTo(func() float32 {
		if show.Get() {
			return t.Space(30)
		}
		return t.Space(12)
	}, a)
	r := ui.AnimateTo(func() float32 {
		if show.Get() {
			return float32(t.Radius)
		}
		return t.Space(6)
	}, a)
	shell := ui.Column().Style(s.Align(s.Start), s.Gap(t.Space(2)))
	root := ui.ButtonBase().Label(label)
	kit.Click(root, sound.Swipe, func() {
		show.Set(!show.Get())
		shell.SetChanged()
		kit.Log("Morph", "toggled", "open", show.Get())
	})
	root.Style(s.Width(w.Get), s.Height(h.Get), s.Radius(r.Get), s.Overflow(s.Clip), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	return shell.Children(func() {
		slidePages(page, t.Space(8), func() {
			// 换页由 page 触发，这一轮里 show 已经落定：体内 peek，绑定交给信号自己。
			kit.Press(root.Checked(show)).Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold)) })
			if show.Peek() {
				ui.Column().Style(s.Padding(t.Space(2)), fadeSwap).Children(content)
			}
		})
	})
}

func unitInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
