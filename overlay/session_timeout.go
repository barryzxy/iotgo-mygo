package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SessionTimeoutOptions tune a SessionTimeout.
type SessionTimeoutOptions struct {
	Title, Stay, Leave string
	// Text takes the seconds left.
	Text string
}

// SessionTimeout counts down to deadline; it closes itself at zero.
func SessionTimeout(deadline time.Time, open *bool, o SessionTimeoutOptions) (root, stay, leave ui.Element) {
	c := ui.Current()
	if deadline.IsZero() || open == nil {
		panic("overlay: SessionTimeout needs a deadline and open")
	}
	def(&o.Title, "Still there?")
	def(&o.Text, "You will be signed out in %d s.")
	def(&o.Stay, "Stay signed in")
	def(&o.Leave, "Sign out")
	t := c.Theme()
	root = ui.Box()
	now := c.Now()
	left := deadline.Sub(now)
	if *open && left <= 0 {
		*open = false
		root.SetChanged()
		kit.Log("SessionTimeout", "expired")
	}
	secs := int64((left + time.Second - 1) / time.Second)
	if *open {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(left - time.Duration(secs-1)*time.Second)
	}
	shut := func(why string) {
		*open = false
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("SessionTimeout", why)
	}
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(90), o.Title, nil, func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			clock := ui.Icon(icon.Must("timer")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Warning))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			clock.Style(s.Rotate(12 * (clock.Loop("tick", time.Second, ui.Bounce(ui.EaseInOut)) - 0.5)))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		})
		kit.Numeric(fmt.Sprintf(o.Text, max(secs, 0))).Style(s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			leave = quiet(o.Leave)
			leave.OnClick(func() {
				shut("left")
			})
			stay = primary(o.Stay, s.Palette.Accent, s.Palette.AccentText)
			stay.OnClick(func() {
				shut("stayed")
			})
		})
	}).Dismissed() {
		root.SetChanged()
	}
	if opened, _ := moved(root, *open, "SessionTimeout"); opened {
		sound.Play(sound.Warning)
	}
	return root, stay, leave
}
