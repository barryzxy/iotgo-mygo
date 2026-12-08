package datetime

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeadlineBadgeOptions tune a DeadlineBadge.
type DeadlineBadgeOptions struct {
	// Overdue and Today are copy; Later formats days left.
	Overdue, Today, Later string
}

// DeadlineBadge says how far off due is; overdue pulses.
func DeadlineBadge(due time.Time, o DeadlineBadgeOptions) ui.Element {
	c := ui.Current()
	if due.IsZero() {
		panic("datetime: DeadlineBadge needs a due date")
	}
	def(&o.Overdue, "Overdue")
	def(&o.Today, "Due today")
	def(&o.Later, "In %d d")
	t := c.Theme()
	now := c.Now()
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(tomorrow(now).Sub(now))
	n := days(now, due)
	text, bg := fmt.Sprintf(o.Later, n), s.Palette.Accent
	switch {
	case n < 0:
		text, bg = o.Overdue, s.Palette.Danger
	case n == 0:
		text, bg = o.Today, s.Palette.Warning
	}
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.TextColor(s.Palette.AccentText))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Smooth).Get))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if n < 0 {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		k := 1 + 0.06*root.Loop("pulse", 1200*time.Millisecond, ui.Bounce(ui.EaseInOut))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		root.Style(s.ScaleX(k), s.ScaleY(k))
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
	})
}
