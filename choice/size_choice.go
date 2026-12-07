package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for _, s := range sizes {
			out := slices.Contains(unavailable, s)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s)
			// TODO(mygo 1.0): .MinWidth(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(selected, s).Label(s).Disabled(out).Style(style.MinWidth(t.Space(11)), style.Height(t.Space(9)), style.Padding(0, t.Space(2)), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))
			bg, edge, fg := style.Palette.Background, style.Palette.Border, style.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case *selected == s:
				bg, edge, fg = style.Palette.Accent.Alpha(0.1), style.Palette.Accent, style.Palette.Accent
			case !out && b.Hovered():
				edge = t.Border.Mix(t.Text, 0.3)
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, quick)).Border(1, b.AnimateColor("edge", edge, quick)).
				TextColor(b.AnimateColor("fg", fg, quick))
			if out {
				b.DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
					var strike ui.Path
					p.StrokePath(strike.MoveTo(r.X, r.Y+r.H).LineTo(r.X+r.W, r.Y), 1, style.Palette.Border)
				}))
			}
			kit.Press(b).Children(func() { ui.Text(s).Style(style.FontWeight(style.Bold)) })
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
	if changed {
		root.SetChanged()
		kit.Log("SizeChoice", "selected", "index", slices.Index(sizes, *selected))
	}
	return root
}
