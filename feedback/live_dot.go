package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LiveDotOptions tune a LiveDot.
type LiveDotOptions struct {
	// Text follows the dot; "LIVE" when empty.
	Text string
}

// LiveDot is a pulsing red dot beside "LIVE".
func LiveDot(o LiveDotOptions) ui.Element {
	c := ui.Current()
	if o.Text == "" {
		o.Text = "LIVE"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.
		Danger.Alpha(0.12))).Role(ui.RoleStatus).Label(o.Text)
	return root.Children(func() {
		d := t.Space(2)
		ui.Box().Style(s.Width(d), s.Height(d)).Children(func() {
			halo := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(999))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			k := halo.Loop("pulse", 1200*time.Millisecond, ui.EaseOut)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			halo.Style(s.Background(s.Palette.Danger.Alpha(0.5*(1-k)))).Style(s.ScaleX(1+1.2*k), s.ScaleY(1+1.2*k))
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(999), s.Background(s.Palette.Danger))
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .LetterSpacing(t.Rem(0.04)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.LetterSpacing(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Text).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.LetterSpacing(t.Rem(0.04)), s.TextColor(s.Palette.Danger))
	})
}
