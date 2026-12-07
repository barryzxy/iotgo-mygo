package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypeCount is one file type, a sample name and count.
type TypeCount struct {
	Kind string
	// Sample names a file of the kind, choosing the icon.
	Sample string
	Count  int
}

// FileTypeFilter toggles one type chip with its count; cue Toggle.
func FileTypeFilter(label string, types []TypeCount, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(types) == 0 || selected == nil || *selected < -1 || *selected >= len(types) {
		panic(fmt.Sprintf("files: FileTypeFilter %q needs types and a selection or -1", label))
	}
	seen := map[string]bool{}
	for _, it := range types {
		if it.Kind == "" || seen[it.Kind] || it.Count < 0 {
			panic(fmt.Sprintf("files: FileTypeFilter %q needs unique kinds and counts not below zero", label))
		}
		seen[it.Kind] = true
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, it := range types {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(it.Kind)
			on := i == *selected
			f := FileItem{Name: it.Sample}
			ink := kindInk(t, f)
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(it.Kind+" "+strconv.Itoa(it.Count)).Tooltip(it.Kind).Style(s.Padding(t.Space(1), t.Space(1.5), t.Space(1), t.Space(2)), s.Radius(999)).Checked(on))
			kit.Stagger(root, b, i)
			b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.16), unit(on)), ui.Snappy))
			b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(on)), ui.Snappy))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(icon.Must(itemGlyph(f))).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true), s.TextColor(ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(it.Kind).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
					kit.Numeric(strconv.Itoa(it.Count)).FontSize(t.Rem(0.7)).Bold().Shrink(0).TextColor(s.Palette.TextMuted).
						Padding(0, t.Space(1.5)).Radius(999).Background(s.Palette.Surface)
				})
			})
			if b.Clicked() {
				*selected = i
				if on {
					*selected = -1
				}
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("FileTypeFilter", "selected", "index", *selected)
			}
		}
	})
	return root
}
