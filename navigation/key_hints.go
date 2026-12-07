package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyHint is a shortcut's keys and what it does.
type KeyHint struct {
	Keys  []string
	Label string
}

// KeyHints is a footer of shortcut hints.
func KeyHints(label string, hints []KeyHint) ui.Element {
	c := ui.Current()
	if label == "" || len(hints) == 0 {
		panic(fmt.Sprintf("navigation: KeyHints %q needs hints", label))
	}
	for _, h := range hints {
		if len(h.Keys) == 0 || h.Label == "" {
			panic(fmt.Sprintf("navigation: KeyHints %q hints need keys and a label", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(4)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius)).Label(label)
	return root.Children(func() {
		for i, h := range hints {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			hint := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(hint, s.Transform{Y: t.Space(1)}, time.Duration(i)*50*time.Millisecond).Children(func() {
				for j, k := range h.Keys {
					c.Key(j)
					typography.Kbd(k, false)
				}
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(h.Label).Style(s.Padding(0, 0, 0, t.Space(1)))
			})
		}
	})
}
