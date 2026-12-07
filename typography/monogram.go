package typography

import (
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Monogram is a colored circle of name initials.
func Monogram(name string) ui.Element {
	c := ui.Current()
	words := strings.Fields(name)
	if len(words) == 0 {
		panic("typography: Monogram needs a name")
	}
	initials := make([]rune, 0, 2)
	var hash uint32
	for _, r := range name {
		hash = hash*31 + uint32(r)
	}
	for _, word := range words {
		for _, r := range word {
			initials = append(initials, unicode.ToUpper(r))
			break
		}
		if len(initials) == 2 {
			break
		}
	}
	t := c.Theme()
	palette := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	color := palette[hash%uint32(len(palette))]
	// TODO(mygo 1.0): .Background(color.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(color.Alpha(0.16)), s.TextColor(color), s.FontWeight(s.Bold)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).
		Children(func() {
			ui.Text(string(initials))
		})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Scale: 0.5}, 0)
}
