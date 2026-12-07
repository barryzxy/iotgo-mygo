package media

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// opener is a pill whose chevron turns.
func opener(name, text string, open bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(name+": "+text).Tooltip(name).Style(s.AlignSelf(s.Start), s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered() || open)) }, ui.Snappy).Get))
	return b.Children(func() {
		kit.Numeric(text).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).AnimatePose(s.Transform{Rotate: 180 * unit(open)}, ui.Snappy)
	})
}

// menu lists names under trigger, checking one.
func menu(trigger ui.Element, component, label string, names []string, at *int, open *bool) {
	c := ui.Current()
	t := c.Theme()
	trigger.OnClick(func() {
		*open = !*open
		trigger.SetChanged()
		if *open {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log(component, "toggled", "open", *open)
	})
	shown := *at
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(36))).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0, 0)).Role(ui.RoleMenu).
			Label(label)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		ui.Column().Style(s.Width(s.Fill)).FocusGroup(ui.Vertical).Children(func() {
			for i, name := range names {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				on := i == shown
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				item := kit.Press(ui.ButtonBase().Label(name).Checked(on).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)))
				if on {
					item.AutoFocus()
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(item.Hovered())) }, ui.Snappy).Get)).Children(func() {
					ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true)).Children(func() {
						if on {
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
						}
					})
					ui.Text(name).Style(s.SingleLine(true))
				})
				// TODO(mygo 1.0): this handler changes *at, *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				item.OnClick(func() {
					*at, *open = i, false
					trigger.SetChanged()
					sound.Play(sound.Select)
					kit.Log(component, "chose", "index", i)
				})
			}
		})
	}).Dismissed() {
		trigger.SetChanged()
		kit.Log(component, "dismissed")
	}
}
