package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaitlistOptions word the card; Total is the line's length.
type WaitlistOptions struct {
	Label, Place, Of, Ahead, Next string
	Total                         int
}

// Waitlist shows a position with rolling digits.
func Waitlist(position int, o WaitlistOptions) ui.Element {
	c := ui.Current()
	if position < 1 || o.Total < 0 || (o.Total > 0 && position > o.Total) {
		panic(fmt.Sprintf("schedule: Waitlist position %d of %d is invalid", position, o.Total))
	}
	def(&o.Label, "Your place in line")
	def(&o.Place, "#%d")
	def(&o.Of, "of %d")
	def(&o.Ahead, "%d ahead of you")
	def(&o.Next, "You're next")
	t := c.Theme()
	ahead := position - 1
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("users", s.Palette.Accent)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(2.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Place, position)).Style(s.FontSize(t.Rem(2.4)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			if o.Total > 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Of, o.Total)).Style(s.FontSize(t.Rem(0.9)), s.Padding(0, 0, t.Space(1.5), 0))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			shown := min(ahead, 9)
			for i := range shown {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Background(s.Palette.TextMuted.Alpha(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				dot := ui.Box().Size(t.Space(5), t.Space(5)).Style(s.Radius(999), s.Background(s.Palette.TextMuted.Alpha(0.25)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(dot, s.Transform{Scale: 0.4}, time.Duration(i)*30*time.Millisecond)
			}
			c.Key("you")
			// TODO(mygo 1.0): .Border(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(7), t.Space(7)).Style(s.Radius(999), s.Background(s.Palette.Accent), s.BorderWidth(t.Space(0.75)), s.BorderColor(s.Palette.Accent.Alpha(0.3)))
		})
		text := fmt.Sprintf(o.Ahead, ahead)
		if ahead == 0 {
			text = o.Next
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(text).Style(s.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
	})
	return root
}
