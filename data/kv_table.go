package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pair is a key and its value.
type Pair struct{ Key, Value string }

// KVTableOptions tune a KVTable.
type KVTableOptions struct {
	// Copy takes the key.
	Copy string
}

// KVTable lists keys and values to copy.
func KVTable(label string, pairs []Pair, o KVTableOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(pairs) == 0 {
		panic(fmt.Sprintf("data: KVTable %q needs pairs", label))
	}
	var keys []string
	for _, p := range pairs {
		keys = append(keys, p.Key)
	}
	unique("KVTable", label, keys)
	def(&o.Copy, "Copy %s")
	t := c.Theme()
	root := frame(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	copied := ui.Local(root, "copied", func() int { return -1 })
	at := ui.Local(root, "at", func() time.Time { return time.Time{} })
	now := c.Now()
	if *copied >= 0 {
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		// TODO(mygo 1.0): .Add is not in 1.0: see docs/ui/migration.md
		if left := at.Add(1500 * time.Millisecond).Sub(now); left > 0 {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(left)
		} else {
			*copied = -1
		}
	}
	root.Children(func() {
		for i, p := range pairs {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			hovered(false).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(p.Key).Style(s.Width(t.Space(36)), s.NoShrink(true), s.SingleLine(true))
				ui.Text(p.Value).Style(s.Grow(1), s.SingleLine(true))
				name := fmt.Sprintf(o.Copy, p.Key)
				b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					glyph, ink := "copy", s.Palette.TextMuted
					if *copied == i {
						glyph, ink = "check", s.Palette.Success
					}
					ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
				})
				// TODO(mygo 1.0): this handler changes *copied, *at, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					c.WriteClipboard(p.Value)
					*copied, *at = i, now
					// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
					c.After(1500 * time.Millisecond)
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("KVTable", "copied", "index", i)
				})
			})
		}
	})
	return root
}
