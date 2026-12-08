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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleList)
	root.Children(func() {
		for i, b := range beats {

			last := i == len(beats)-1
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch)).Role(ui.RoleListItem)
			kit.Stagger(root, row, i).Children(func() {
				ui.Column().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
					ink := s.Palette.TextMuted
					if last {
						ink = s.Palette.Accent
					}
					kit.Arrive(tile(b.Icon, ink, t.Space(8)).Style(s.Radius(999)), s.Transform{Scale: 0.6}, 0)
					if !last {
						ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(4)), s.Background(s.Palette.Border))
					}
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(0.5), 0, t.Space(5), 0)).Children(func() {
					ui.Text(b.Date.Format(o.Date)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					ui.Text(b.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
					if b.Text != "" {
						kit.Muted(b.Text).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
					}
				})
			}).Key(i)

		}
	})
	return root
}
