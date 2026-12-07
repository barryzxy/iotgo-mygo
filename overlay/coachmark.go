package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoachmarkOptions tune a Coachmark.
type CoachmarkOptions struct {
	// GotIt names the dismiss button.
	GotIt string
}

// Coachmark is one tip at a pulsing anchor.
func Coachmark(anchor ui.Element, title, text string, open *bool, o CoachmarkOptions) ui.Element {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: Coachmark %q needs open", title))
	}
	def(&o.GotIt, "Got it")
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *open {
		ui.Overlay(func() {
			// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
			dot := ui.Box().AttachTo(anchor, s.AnchorTopRight, s.AnchorCenter).Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.Radius(999), s.Background(s.Palette.
				Accent)).PassThrough(true)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			k := dot.Loop("pulse", 1400*time.Millisecond, ui.EaseOut)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			dot.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Accent.Alpha(0.5*(1-k)))).Style(s.ScaleX(1+k), s.ScaleY(1+k))
			// TODO(mygo 1.0): .Margin(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(t.Space(68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			card := ui.Column().AttachTo(anchor, s.AnchorBottom, s.AnchorTop).Style(s.Margin(t.Space(3), 0, 0, 0), s.Width(t.Space(68)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Accent), s.TextColor(s.Palette.
				AccentText)).Role(ui.RoleDialog).Label(title)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(card, s.Transform{Y: -t.Space(2)}, 0).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(t.Rem(0.9)))
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(o.GotIt).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.AccentText.Alpha(0.16 + 0.1*unit(b.Hovered())) }, ui.Snappy).Get)).
						Children(func() { ui.Text(o.GotIt).Style(s.FontWeight(s.Bold)) })
					// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						*open = false
						root.SetChanged()
					})
				})
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			card.OverlayShortcut(0, ui.KeyEscape, func() {
				*open = false
				root.SetChanged()
			})
		})
	}
	if _, closed := moved(root, *open, "Coachmark"); closed {
		sound.Play(sound.Close)
	}
	return root
}
