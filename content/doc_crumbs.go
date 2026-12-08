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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		glyph("book-open", 14).Style(s.TextColor(s.Palette.TextMuted))
		for i, p := range path {
			last := i == len(path)-1
			part := ui.Row().Key(i).Style(s.Gap(t.Space(1)), s.Align(s.Center), s.MinWidth(0))
			kit.Stagger(root, part, i).Children(func() {
				glyph("chevron-right", 12).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				txt := ui.Text(p).Style(s.FontSize(t.Rem(0.78)), s.MinWidth(0), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				if last {
					txt.Style(s.FontWeight(s.Bold)).Style(s.TextColor(s.Palette.Text))
				} else {
					txt.Style(s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
}
