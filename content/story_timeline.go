package content

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Beat is a dated moment in a story.
type Beat struct {
	Date              time.Time
	Title, Text, Icon string
}

// StoryTimelineOptions set the date layout.
type StoryTimelineOptions struct{ Date string }

// StoryTimeline is dated beats along a rail, oldest first.
func StoryTimeline(beats []Beat, o StoryTimelineOptions) ui.Element {
	c := ui.Current()
	def(&o.Date, "Jan 2006")
	if len(beats) == 0 {
		panic("content: StoryTimeline needs beats")
	}
	for i, b := range beats {
		if strings.TrimSpace(b.Title) == "" || b.Icon == "" || b.Date.IsZero() {
			panic(fmt.Sprintf("content: StoryTimeline beat %q needs a title, an icon and a date", b.Title))
		}
		if i > 0 && b.Date.Before(beats[i-1].Date) {
			panic(fmt.Sprintf("content: StoryTimeline beat %q comes before the one above it", b.Title))
		}
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleList)
	root.Children(func() {
		for i, b := range beats {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			last := i == len(beats)-1
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch)).Role(ui.RoleListItem)
			kit.Stagger(root, row, i).Children(func() {
				ui.Column().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
					ink := s.Palette.TextMuted
					if last {
						ink = s.Palette.Accent
					}
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(tile(b.Icon, ink, t.Space(8)).Style(s.Radius(999)), s.Transform{Scale: 0.6}, 0)
					if !last {
						// TODO(mygo 1.0): .MinHeight(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(4)), s.Background(s.Palette.Border))
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(0.5), 0, t.Space(5), 0)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(b.Date.Format(o.Date)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(b.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
					if b.Text != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(b.Text).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
					}
				})
			})
		}
	})
	return root
}
