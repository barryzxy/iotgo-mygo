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
	t := ui.Untrack(c.Theme)
	palette := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	color := palette[hash%uint32(len(palette))]
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(color.Alpha(0.16)), s.TextColor(color), s.FontWeight(s.Bold)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).
		Children(func() {
			ui.Text(string(initials))
		})
	return kit.Arrive(root, s.Transform{Scale: 0.5}, 0)
}
