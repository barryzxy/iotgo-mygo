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
	t := ui.Untrack(c.Theme)
	root := frame(label)
	// copied is the row whose value went to the clipboard: its button shows a
	// check for a moment, and the glyph and the lit tint read it as they
	// paint.
	copied := ui.NewSignal(-1)
	root.Children(func() {
		for i, p := range pairs {
			i, p := i, p
			hovered(nil).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				kit.Muted(p.Key).Style(s.Width(t.Space(36)), s.NoShrink(true), s.SingleLine(true))
				ui.Text(p.Value).Style(s.Grow(1), s.SingleLine(true))
				name := fmt.Sprintf(o.Copy, p.Key)
				b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
					ui.Icon(func() *ui.SVG {
						if copied.Get() == i {
							return icon.Must("check")
						}
						return icon.Must("copy")
					}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).
						Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
							if copied.Get() == i {
								return s.Palette.Success
							}
							return s.Palette.TextMuted
						}, ui.Snappy).Get)).ContentTransition(ui.ContentTransition{})
				})
				b.OnClick(func() {
					c.WriteClipboard(p.Value)
					copied.Set(i)
					// The check turns back to a copy once the moment has passed.
					c.After(1500*time.Millisecond, func() {
						if copied.Peek() == i {
							copied.Set(-1)
						}
					})
					sound.Play(sound.Pop)
					kit.Log("KVTable", "copied", "index", i)
				})
			}).Key(i)
		}
	})
	return root
}
