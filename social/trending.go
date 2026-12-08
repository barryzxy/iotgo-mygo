package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Topic is one ranked trending topic; Category is optional.
type Topic struct {
	Tag, Category string
	Posts         int
}

// TrendingOptions word the card; Posts formats the grouped count.
type TrendingOptions struct{ Title, Posts string }

// Trending ranks trending topics.
func Trending(topics []Topic, o TrendingOptions) ui.Element {
	c := ui.Current()
	if len(topics) == 0 {
		panic("social: Trending needs topics")
	}
	tags := make([]string, len(topics))
	for i, topic := range topics {
		if topic.Posts < 0 {
			panic(fmt.Sprintf("social: Trending topic %q has negative posts", topic.Tag))
		}
		tags[i] = topic.Tag
	}
	unique("Trending", tags)
	def(&o.Title, "Trending")
	def(&o.Posts, "%s posts")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("trending-up", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, topic := range topics {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(topic.Tag)
				// Hover used to be read off the element each frame; the view is made once
				// now, so the state lives in a signal that OnHover feeds and the binding reads.
				hovered := ui.NewSignal(false)
				row.OnHover(hovered.Set)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hovered.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					rank := kit.Numeric(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(t.Space(5)), s.NoShrink(true))
					rank.Style(s.TextColor(s.Palette.TextMuted))
					if i < 3 {
						rank.Style(s.TextColor(s.Palette.Accent))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						if topic.Category != "" {
							kit.Muted(topic.Category).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
						ui.Text(topic.Tag).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						kit.Numeric(fmt.Sprintf(o.Posts, number(topic.Posts))).Style(s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted))
					})
					if i == 0 {
						glyph("flame", 16).Style(s.TextColor(s.Palette.Danger))
					}
				})
			}
		})
	})
	return root
}
