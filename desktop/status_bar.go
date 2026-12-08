package desktop

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusItem is a fact; Tone: muted, good, warning, bad.
type StatusItem struct {
	Icon, Text string
	Tone       int
}

// StatusBar is a window's status bar, items left and right.
func StatusBar(left, right []StatusItem) ui.Element {
	c := ui.Current()
	for _, it := range append(append([]StatusItem{}, left...), right...) {
		if strings.TrimSpace(it.Text) == "" || it.Tone < 0 || it.Tone > 3 {
			panic(fmt.Sprintf("desktop: StatusBar item %q needs text and tone 0 to 3", it.Text))
		}
	}
	t := c.Theme()
	inks := [4]s.Color{s.Palette.TextMuted, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Background(s.Palette.
		SurfaceHover), s.BorderColor(s.Palette.
		Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleStatus)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// Facts never shrink; a full line wraps.
	fact := func(side, i int, it StatusItem) {
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			if it.Icon != "" {
				glyph(it.Icon, 12).Style(s.TextColor(inks[it.Tone]))
			} else if it.Tone > 0 {
				ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(inks[it.Tone]))
			}
			ui.Text(it.Text).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
		}).Key([2]int{side, i})
	}
	return root.Children(func() {
		for i, it := range left {
			fact(0, i, it)
		}
		ui.Box().Style(s.Grow(1)).Key("spacer")
		for i, it := range right {
			fact(1, i, it)
		}
	})
}
