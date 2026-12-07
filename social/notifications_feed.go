package social

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SocialNotification is one grouped social notification.
type SocialNotification struct {
	ID, Kind, Time string
	Actors         []string
}

// NotificationsFeedOptions word the groups; Like and Follow take the actors.
type NotificationsFeedOptions struct{ Likes, Follows, Like, Follow, Two, Many string }

// NotificationsFeed groups likes and follows.
func NotificationsFeed(notifications []SocialNotification, o NotificationsFeedOptions) ui.Element {
	c := ui.Current()
	if len(notifications) == 0 {
		panic("social: NotificationsFeed needs notifications")
	}
	ids := make([]string, len(notifications))
	for i, notice := range notifications {
		if notice.Time == "" || len(notice.Actors) == 0 || slices.Contains(notice.Actors, "") {
			panic(fmt.Sprintf("social: NotificationsFeed notice %q needs a time and actors", notice.ID))
		}
		if notice.Kind != "like" && notice.Kind != "follow" {
			panic(fmt.Sprintf("social: NotificationsFeed notice %q has unknown kind %q", notice.ID, notice.Kind))
		}
		ids[i] = notice.ID
	}
	unique("NotificationsFeed", ids)
	def(&o.Likes, "Likes")
	def(&o.Follows, "New followers")
	def(&o.Like, "%s liked your post")
	def(&o.Follow, "%s followed you")
	def(&o.Two, "%s and %s")
	def(&o.Many, "%s and %d others")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		groups := []struct {
			kind, title, format, mark string
			ink                       s.Color
		}{{"like", o.Likes, o.Like, "heart", s.Palette.Danger}, {"follow", o.Follows, o.Follow, "user-plus", s.Palette.Accent}}
		n := 0
		for g, group := range groups {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(group.kind)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			section := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
			if g > 0 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				section.BorderWidth(1, 0, 0, 0).BorderColor(s.Palette.Border)
			}
			section.Children(func() {
				header := false
				for _, notice := range notifications {
					if notice.Kind != group.kind {
						continue
					}
					if !header {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(group.title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)))
						header = true
					}
					c.Key(notice.ID)
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
					kit.Stagger(root, row, n).Children(func() {
						// TODO(mygo 1.0): .Background(group.ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(group.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(group.ink.Alpha(0.14)), s.TextColor(group.ink)).Children(func() { glyph(group.mark, 16) })
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
							display.AvatarGroup(notice.Actors, display.AvatarGroupOptions{})
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Spans(phrase(group.format, actors(notice.Actors, o))).Style(s.FontSize(t.Rem(0.82)), s.Wrap(true), s.Width(s.Fill))
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(notice.Time).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true), s.AlignSelf(s.Start))
					})
					n++
				}
			})
		}
	})
	return root
}

// actors names one or two, else the first and others.
func actors(names []string, o NotificationsFeedOptions) string {
	switch len(names) {
	case 1:
		return names[0]
	case 2:
		return fmt.Sprintf(o.Two, names[0], names[1])
	}
	return fmt.Sprintf(o.Many, names[0], len(names)-1)
}

// phrase fills format's %s with who, set in bold.
func phrase(format, who string) []ui.Span {
	if strings.Count(format, "%s") != 1 {
		panic(fmt.Sprintf("social: NotificationsFeed format %q needs one %%s", format))
	}
	before, after, _ := strings.Cut(format, "%s")
	return []ui.Span{{Text: before}, {Text: who, Style: s.FontWeight(700)}, {Text: after}}
}
