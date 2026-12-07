package overlay

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is a label, Lucide icon, shortcut text, group heading and whether it
// can be taken at all. Disabled keeps the row visible: hiding
// rows the host cannot run would make the menu change shape
// under the cursor. Such a row reads as ink on paper and takes no click.
type MenuItem struct {
	Label, Icon, Keys, Group string
	Disabled                 bool
}

// Menu is a button opening a styled list of items.
func Menu(label string, list []MenuItem, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	items("Menu", label, list, chosen)
	if open == nil {
		panic("overlay: Menu needs open")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	shown := *chosen
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || trigger.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Text(label).Style(s.SingleLine(true))
			chev := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			chev.Style(s.Rotate(180 * chev.AnimateTo("turn", unit(*open), ui.Snappy)))
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		trigger.OnClick(func() {
			*open = !*open
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			entries(list, shown, func(i int) {
				*chosen, *open = i, false
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Menu", "chose", "index", i)
			})
		}).Dismissed() {
			root.SetChanged()
		}
	})
	if opened, _ := moved(root, *open, "Menu"); opened {
		sound.Play(sound.Open)
	}
	return root
}
