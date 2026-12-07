package desktop

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SourceItem is a sidebar entry; a positive Count shows.
type SourceItem struct {
	Name, Icon string
	Count      int
}

// SourceGroup is a titled run of entries.
type SourceGroup struct {
	Title string
	Items []SourceItem
}

// SourceList is a grouped sidebar list; cue Select.
func SourceList(groups []SourceGroup, current *string) ui.Element {
	c := ui.Current()
	titles, names := make([]string, len(groups)), []string{}
	for i, g := range groups {
		for _, it := range g.Items {
			if it.Icon == "" || it.Count < 0 {
				panic(fmt.Sprintf("desktop: SourceList item %q needs an icon and a count of 0 or more", it.Name))
			}
			names = append(names, it.Name)
		}
		titles[i] = g.Title
	}
	unique("SourceList", titles)
	unique("SourceList", names)
	if current == nil || !slices.Contains(names, *current) {
		panic("desktop: SourceList needs a current item among its items")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2)), s.Background(s.Palette.SurfaceHover)).Role(ui.RoleList)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{X: -t.Space(3)}, 0)
	root.Children(func() {
		for _, g := range groups {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(strconv.Quote(g.Title))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
			list.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(g.Title).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Padding(0, t.Space(2), t.Space(0.5), t.Space(2)))
				for i, it := range g.Items {
					c.Key(strconv.Quote(it.Name))
					on := it.Name == *current
					// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.ButtonBase().Label(it.Name).Role(ui.RoleListItem).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.Border.Alpha(0.5*unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.16), unit(on)), ui.Snappy))
					kit.Stagger(list, b, i).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .TextColor(b.AnimateColor("mark", t.TextMuted.Mix(t.Accent, unit(on)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							glyph(it.Icon, 16).Style(s.TextColor(b.AnimateColor("mark", t.TextMuted.Mix(t.Accent, unit(on)), ui.Snappy)))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(it.Name).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if it.Count > 0 {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(strconv.Itoa(it.Count)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
							}
						})
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						*current = it.Name
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SourceList", "picked")
					}
				}
			})
		}
	})
	return root
}
