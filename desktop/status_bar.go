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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Background(s.Palette.
		SurfaceHover), s.BorderColor(s.Palette.
		Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleStatus)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// Facts never shrink; a full line wraps.
	fact := func(side, i int, it StatusItem) {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key([2]int{side, i})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			if it.Icon != "" {
				// TODO(mygo 1.0): .TextColor(inks[it.Tone]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph(it.Icon, 12).Style(s.TextColor(inks[it.Tone]))
			} else if it.Tone > 0 {
				// TODO(mygo 1.0): .Background(inks[it.Tone]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(t.Space(1.5), t.Space(1.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(inks[it.Tone]))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(it.Text).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
		})
	}
	return root.Children(func() {
		for i, it := range left {
			fact(0, i, it)
		}
		c.Key("spacer")
		ui.Box().Style(s.Grow(1))
		for i, it := range right {
			fact(1, i, it)
		}
	})
}
