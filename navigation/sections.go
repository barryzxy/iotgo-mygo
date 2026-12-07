package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// sectioned builds titled sections in a scroll that st tracks.
func sectioned(st *ui.ScrollState, titles []string, section func(i int)) (tops func() []float32) {
	c := ui.Current()
	t := c.Theme()
	var secs []ui.Element
	ui.ScrollView().Style(style.Grow(1)).TrackScroll(st).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			for i, title := range titles {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				s := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
				s.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)))
					section(i)
				})
				secs = append(secs, s)
			}
		})
	})
	return func() []float32 {
		out := make([]float32, len(secs))
		for i, s := range secs {
			out[i] = s.LayoutBounds().Y - secs[0].LayoutBounds().Y
		}
		return out
	}
}

// opener is a menu trigger whose chevron turns while open.
func opener(label string, open, link bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Gap(t.Space(1)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius))).Expanded(open)
	bg, fg := style.Palette.SurfaceHover.Alpha(0), style.Palette.Text
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case link:
		fg = style.Palette.Accent
	case open || b.Hovered():
		bg = style.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Background(b.AnimateColor("bg", bg, ui.Snappy)).TextColor(fg).Children(func() {
		ui.Text(label).Style(style.SingleLine(true))
		chev := ui.Icon(icon.Must("chevron-down")).Size(theme.IconSizePx, theme.IconSizePx)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		chev.Rotate(180 * chev.AnimateTo("turn", unit(open), ui.Snappy))
	})
}

// toggled flips open on a click, cueing Open.
func toggled(b ui.Element, open *bool) {
	if b.Clicked() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
		}
	}
}

// reopened marks root changed when the open menu moved.
func reopened[T comparable](root ui.Element, was, now T, component string) {
	if was != now {
		root.SetChanged()
		kit.Log(component, "open", now)
	}
}

// popup opens body in an arriving panel under trigger.
func popup(trigger ui.Element, open *bool, body func()) {
	c := ui.Current()
	t := c.Theme()
	toggled(trigger, open)
	ui.Popover(trigger, open, func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Column().Style(style.Gap(t.Space(0.5)), style.Padding(t.Space(1))), style.Transform{Scale: 0.96}, 0).Children(body)
	})
}

// checked is a menu row with a popping check.
func checked(label string, on bool, lead func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return rowBase(label).Checked(on).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			if lead != nil {
				lead()
			}
			ui.Text(label).Style(style.Grow(1), style.SingleLine(true))
			mark := ui.Box().Size(theme.IconSizePx, theme.IconSizePx).Style(style.NoShrink(true))
			if on {
				mark.Children(func() {
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(ui.Icon(icon.Must("check")).Size(theme.IconSizePx, theme.IconSizePx).Style(style.TextColor(style.Palette.Accent)), style.Transform{Scale: 0.5}, 0)
				})
			}
		})
	})
}
