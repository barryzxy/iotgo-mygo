package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompressOptions word the change, "%s" taking the size.
type CompressOptions struct {
	Smaller, Larger, Before, After string
}

// Compress shows sizes before and after compression as two bars.
func Compress(label string, before, after int64, o CompressOptions) ui.Element {
	c := ui.Current()
	if label == "" || before < 0 || after < 0 {
		panic(fmt.Sprintf("files: Compress %q needs sizes not below zero", label))
	}
	def(&o.Smaller, "%s smaller")
	def(&o.Larger, "%s larger")
	def(&o.Before, "Before")
	def(&o.After, "After")
	t := c.Theme()
	format, delta, ink := o.Smaller, before-after, s.Palette.Success
	if after > before {
		format, delta, ink = o.Larger, after-before, s.Palette.Warning
	}
	biggest := max(before, after, 1)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		kit.CardHead("minimize-2", label, func() {
			kit.Chip(fmt.Sprintf(format, sizeLabel(delta)), ink)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3))).Children(func() {
			bar := func(key, name string, bytes int64, ink s.Color) {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(key)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(name).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(14)), s.NoShrink(true))
					ui.Box().Style(s.Grow(1)).Children(func() { progressBar(float64(bytes)/float64(biggest), ink) })
					// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(bytes).Style(s.Width(t.Space(16)), s.NoShrink(true), s.TextAlign(s.End))
				})
			}
			bar("before", o.Before, before, s.Palette.TextMuted)
			bar("after", o.After, after, ink)
		})
	})
	return root
}

// sizeLabel is a byte size in decimal units, as Bytes.
func sizeLabel(n int64) string {
	units := [...]string{"B", "KB", "MB", "GB", "TB"}
	v, u := float64(n), 0
	for v >= 1000 && u < len(units)-1 {
		v /= 1000
		u++
	}
	if u == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", v, units[u])
}
