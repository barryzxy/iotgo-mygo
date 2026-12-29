package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SizeChoice is size boxes; unavailable ones are struck through.
func SizeChoice(label string, sizes, unavailable []string, selected *string) ui.Element {
	c := ui.Current()
	distinct("SizeChoice", sizes)
	for _, u := range unavailable {
		if !slices.Contains(sizes, u) {
			panic("choice: SizeChoice unavailable size is unknown")
		}
	}
	if label == "" || selected == nil || *selected != "" && (!slices.Contains(sizes, *selected) || slices.Contains(unavailable, *selected)) {
		panic("choice: SizeChoice needs a label and an empty or available selection")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for _, size := range sizes {
			size := size
			out := slices.Contains(unavailable, size)
			b := ui.RadioBase(sel, size).Label(size).Disabled(out).Style(style.MinWidth(t.Space(11)), style.Height(t.Space(9)), style.Padding(0, t.Space(2)), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)).Key(size)
			b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == size {
					return theme.AccentSoft()
				}
				return style.Palette.Background
			}, quick).Get), style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == size {
					return style.Palette.Accent
				}
				return style.Palette.Border
			}, quick).Get), style.TextColor(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == size {
					return style.Palette.Accent
				}
				return style.Palette.Text
			}, quick).Get), style.Hover(style.BorderColor(t.Border.Mix(t.Text, 0.3))), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			if out {
				b.DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
					var strike ui.Path
					p.StrokePath(strike.MoveTo(r.X, r.Y+r.H).LineTo(r.X+r.W, r.Y), 1, style.Palette.Border)
				}))
			}
			kit.Press(b).Children(func() { ui.Text(size).Style(style.FontWeight(style.Bold)) })
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("SizeChoice", "selected", "index", slices.Index(sizes, sel.Get()))
			})
		}
	})
	return group.Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
}
