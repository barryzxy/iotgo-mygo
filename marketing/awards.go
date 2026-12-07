package marketing

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Award is one badge; Icon defaults to an award ribbon.
type Award struct{ Title, Org, Year, Icon string }

// AwardsOptions word the row.
type AwardsOptions struct{ Title string }

// Awards is a row of award badges.
func Awards(awards []Award, o AwardsOptions) ui.Element {
	c := ui.Current()
	if len(awards) == 0 {
		panic(fmt.Sprintf("marketing: Awards %q needs awards", o.Title))
	}
	titles := make([]string, len(awards))
	for i, a := range awards {
		titles[i] = a.Title
	}
	unique("Awards", titles)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, "")
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(4)), s.Justify(s.Center)).Children(func() {
			for i, a := range awards {
				mark := a.Icon
				if mark == "" {
					mark = "award"
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(a.Title))
				// TODO(mygo 1.0): .Width(t.Space(32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				badge := ui.Column().Style(s.Width(t.Space(32)), s.Gap(t.Space(1.5)), s.Align(s.Center))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(badge, s.Transform{Scale: 0.6, Rotate: -12}, time.Duration(i)*80*time.Millisecond).Children(func() {
					// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(14), t.Space(14)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.12)), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
						Warning.Alpha(0.4)), s.TextColor(s.Palette.
						Warning)).Children(func() { glyph(mark, 26) })
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(a.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
					if a.Org != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(a.Org).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
					}
					if a.Year != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(a.Year).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.NoShrink(true))
					}
				})
			}
		})
	})
	return root
}
