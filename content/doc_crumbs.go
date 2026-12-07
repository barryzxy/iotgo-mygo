package content

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocCrumbs is a doc page's path, current part last.
func DocCrumbs(path []string) ui.Element {
	c := ui.Current()
	if len(path) == 0 {
		panic("content: DocCrumbs needs a path")
	}
	for _, p := range path {
		if strings.TrimSpace(p) == "" {
			panic("content: DocCrumbs has a blank part")
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		glyph("book-open", 14).Style(s.TextColor(s.Palette.TextMuted))
		for i, p := range path {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			last := i == len(path)-1
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			part := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.MinWidth(0))
			kit.Stagger(root, part, i).Children(func() {
				// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph("chevron-right", 12).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				txt := ui.Text(p).Style(s.FontSize(t.Rem(0.78)), s.MinWidth(0), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				if last {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.FontWeight(s.Bold)).Style(s.TextColor(s.Palette.Text))
				} else {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
}
