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
	c.After(tomorrow(now).Sub(now))
	n := days(now, due)
	text, bg := fmt.Sprintf(o.Later, n), s.Palette.Accent
	switch {
	case n < 0:
		text, bg = o.Overdue, s.Palette.Danger
	case n == 0:
		text, bg = o.Today, s.Palette.Warning
	}
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.TextColor(s.Palette.AccentText))
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Smooth).Get))
	if n < 0 {
		k := 1 + 0.06*root.Loop("pulse", 1200*time.Millisecond, ui.Bounce(ui.EaseInOut))
		root.Style(s.ScaleX(k), s.ScaleY(k))
	}
	return root.Children(func() {
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
	})
}
