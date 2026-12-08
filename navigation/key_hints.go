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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(4)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius)).Label(label)
	return root.Children(func() {
		for i, h := range hints {
			hint := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Key(i)
			kit.Arrive(hint, s.Transform{Y: t.Space(1)}, time.Duration(i)*50*time.Millisecond).Children(func() {
				for j, k := range h.Keys {
					typography.Kbd(k, ui.NewSignal(false)).Key(j)
				}
				kit.Muted(h.Label).Style(s.Padding(0, 0, 0, t.Space(1)))
			})
		}
	})
}
