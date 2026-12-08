package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OptionCard is a radio card with an animated border.
func OptionCard(title, body, value string, selected *string) ui.Element {
	c := ui.Current()
	if selected == nil || title == "" {
		panic("choice: " + who("OptionCard", title) + " needs a title and selection")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	root := ui.RadioBase(sel, value).Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius))
	on := func() bool { return sel.Get() == value }
	rootHot := wireHover(root)
	// 颜色要跟着选中和悬停变：动画在体外建一次，compute 里读信号，别在 Dynamic 现造。
	fill := ui.AnimateColorTo(func() s.Color {
		if on() {
			return s.Palette.Accent.Alpha(0.06)
		}
		return s.Palette.Background
	}, ui.Snappy)
	edge := ui.AnimateColorTo(func() s.Color {
		switch {
		case on():
			return s.Palette.Accent
		case rootHot.Get():
			return t.Border.Mix(t.Text, 0.25)
		}
		return s.Palette.Border
	}, ui.Snappy)
	root.Style(s.Background(fill.Get), s.BorderWidth(1), s.BorderColor(edge.Get), s.Align(s.Start), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	root.Children(func() {
		dot(on)
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			if body != "" {
				kit.Muted(body)
			}
		})
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("OptionCard", "selected")
	})
	return root
}
