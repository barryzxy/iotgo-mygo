package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Action is an action's label and Lucide icon.
type Action struct{ Label, Icon string }

// BulkBarOptions tune a BulkBar.
type BulkBarOptions struct {
	// Selected takes the count.
	Selected, Clear string
}

// BulkBar slides up actions while count > 0.
func BulkBar(count int, actions []Action, chosen *int, o BulkBarOptions) (root, clear ui.Element) {
	c := ui.Current()
	actionsValid("BulkBar", actions)
	if count < 0 || chosen == nil || *chosen < -1 || *chosen >= len(actions) {
		panic("data: BulkBar needs a count and a choice")
	}
	def(&o.Selected, "%d selected")
	def(&o.Clear, "Clear selection")
	t := c.Theme()
	fill, ink := s.Palette.Inverse, s.Palette.InverseText
	if fill.A == 0 {
		fill = s.Palette.Text
	}
	if ink.A == 0 {
		ink = s.Palette.Background
	}
	root = ui.Box().Style(s.Width(s.Fill))
	root.Children(func() {
		if count == 0 {
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Shadow(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		bar := ui.Row().Key("bar").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius*1.5), s.Background(fill), s.TextColor(ink), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.2)})).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Exit: &ui.Motion{Y: t.Space(6)}})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(bar, s.Transform{Y: t.Space(6)}, 0).Children(func() {
			kit.Numeric(fmt.Sprintf(o.Selected, count)).Style(s.FontWeight(s.Bold), s.Grow(1))
			for i, a := range actions {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(a.Label).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", ink.Alpha(0.12*unit(b.Hovered())), ui.Snappy)).Children(func() {
					ui.Icon(icon.Must(a.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
					ui.Text(a.Label)
				})
				// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*chosen = i
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("BulkBar", "chose", "index", i, "count", count)
				})
			}
			clear = kit.Press(ui.ButtonBase().Label(o.Clear).Tooltip(o.Clear).Size(t.Space(8), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
			clear.Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx) })
			if clear.Clicked() {
				sound.Play(sound.Tap)
				kit.Log("BulkBar", "cleared")
			}
		})
	})
	return root, clear
}
