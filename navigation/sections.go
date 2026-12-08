package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end) sectioned builds titled sections in a scroll that st tracks.
func sectioned(st *ui.ScrollState, titles []string, section func(i int)) (tops func() []float32) {
	c := ui.Current()
	t := c.Theme()
	var secs []ui.Element
	ui.ScrollView().Style(style.Grow(1)).TrackScroll(st).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			for i, title := range titles {
				s := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Key(i)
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

// opener is a menu trigger whose chevron turns while open. open is a signal so
// the background and the chevron follow the panel after the one-pass view; link
// styles it as a plain accent trigger that never fills on hover.
func opener(label string, open *ui.Signal[bool], link bool) ui.Element {
	t := ui.Current().Theme()
	fg := style.Palette.Text
	if link {
		fg = style.Palette.Accent
	}
	bg := func() style.Color {
		if link {
			return style.Palette.SurfaceHover.Alpha(0)
		}
		return style.Palette.SurfaceHover.Alpha(unit(open.Get()))
	}
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		style.Gap(t.Space(1)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius),
		style.Background(bg),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.TextColor(fg),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	)).Expanded(open)
	b.Children(func() {
		ui.Text(label).Style(style.SingleLine(true))
		turn := ui.AnimateTo(func() float32 { return unit(open.Get()) }, ui.Snappy)
		ui.Icon(icon.Must("chevron-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
			Style(style.Rotate(func() float32 { return 180 * turn.Get() }))
	})
	return b
}

// toggled flips open on a click, cueing Open.
func toggled(b ui.Element, open *ui.Signal[bool]) {
	b.OnClick(func() {
		if open.Set(!open.Peek()); open.Peek() {
			sound.Play(sound.Open)
		}
	})
}

// popup opens body in an arriving panel under trigger, tracking open in a signal.
// In 1.0 ui.Popover takes a *Signal[bool] and a func(panel) that builds content;
// the panel is styled and the body nested inside it, as before.
func popup(trigger ui.Element, open *ui.Signal[bool], body func()) {
	t := ui.Current().Theme()
	toggled(trigger, open)
	ui.Popover(trigger, open, func(panel ui.Element) {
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
			mark := ui.Box().Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.NoShrink(true))
			if on {
				mark.Children(func() {
					kit.Arrive(ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent)), style.Transform{Scale: 0.5}, 0)
				})
			}
		})
	})
}
