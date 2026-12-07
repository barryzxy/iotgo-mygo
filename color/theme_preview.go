package color

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// ThemePreview draws a small window in th; colors animate.
)

func ThemePreview(label string, th *ui.Theme) ui.Element {
	c := ui.Current()
	if label == "" || th == nil {
		panic("color: ThemePreview needs a label and a theme")
	}
	t := c.Theme()
	tint := func(e ui.Element, key string, col s.Color) ui.Element {
		return e.Style(s.Background(ui.AnimateColorTo(func() s.Color { return col }, ui.Smooth).Get))
	}
	bar := func(key string, w float32, col s.Color) {
		tint(ui.Box().Style(s.Width(w), s.Height(t.Space(1.5))).Style(s.Radius(999)), key, col)
	}
	root := ui.Column().Style(s.Width(t.Space(64)), s.Height(t.Space(40))).Style(s.Radius(t.Radius), s.Overflow(s.Clip)).Role(ui.RoleImage).Label(label)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	tint(root, "bg", th.Background).Border(1, root.AnimateColor("edge", th.Border, ui.Smooth))
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingX(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingX(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		top := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(6)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(0, t.Space(2), 0, t.Space(2)))
		tint(top, "top", th.Surface).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, col := range []s.Color{th.Danger, th.Warning, th.Success} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				tint(ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999)), "dot", col)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			side := ui.Column().Style(s.Width(t.Space(16)), s.Height(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)))
			tint(side, "side", th.Surface).Children(func() {
				bar("s1", t.Space(10), th.TextMuted)
				bar("s2", t.Space(8), th.TextMuted)
				bar("s3", t.Space(9), th.Accent)
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
				bar("h", t.Space(24), th.Text)
				bar("b1", t.Space(36), th.TextMuted)
				bar("b2", t.Space(30), th.TextMuted)
				// TODO(mygo 1.0): .Radius(th.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				btn := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(5))).Style(s.Radius(th.Radius), s.Align(s.Center), s.Justify(s.Center))
				tint(btn, "btn", th.Accent).Children(func() { bar("label", t.Space(8), th.AccentText) })
			})
		})
	})
}
