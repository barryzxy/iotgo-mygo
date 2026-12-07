package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Badge is one earned profile badge; Detail is optional.
type Badge struct {
	ID, Name, Icon, Detail string
}

// ProfileBadges shows badges earned by a profile.
func ProfileBadges(badges []Badge) ui.Element {
	c := ui.Current()
	if len(badges) == 0 {
		panic("social: ProfileBadges needs badges")
	}
	ids := make([]string, len(badges))
	for i, badge := range badges {
		if badge.Name == "" || badge.Icon == "" {
			panic(fmt.Sprintf("social: ProfileBadges badge %q needs a name and icon", badge.ID))
		}
		ids[i] = badge.ID
	}
	unique("ProfileBadges", ids)
	t := c.Theme()
	inks := []s.Color{s.Palette.Accent, s.Palette.Warning, s.Palette.Success, s.Palette.Danger}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, badge := range badges {
			ink := inks[i%len(inks)]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(badge.ID)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Background(s.Palette.
				Background), s.MinWidth(0))
			kit.Stagger(root, tile, i).Children(func() {
				// TODO(mygo 1.0): .Background(ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(ink.Alpha(0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				medal := ui.Box().Size(t.Space(11), t.Space(11)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink), s.BorderWidth(1), s.BorderColor(ink.Alpha(0.35)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(medal, s.Transform{Scale: 0.5, Rotate: -20}, 0).Children(func() { glyph(badge.Icon, 20) })
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(badge.Name).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.Center))
				if badge.Detail != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(badge.Detail).Style(s.FontSize(t.Rem(0.68)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.Center))
				}
			})
		}
	})
	return root
}
