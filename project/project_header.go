package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProjectHeaderOptions set the icon; Subtitle is optional.
type ProjectHeaderOptions struct{ Icon, Subtitle string }

// ProjectHeader shows icon, name, and tabs; cue Select.
func ProjectHeader(name string, tab *string, tabs []string, o ProjectHeaderOptions) ui.Element {
	c := ui.Current()
	if name == "" || tab == nil || len(tabs) == 0 {
		panic(fmt.Sprintf("project: ProjectHeader %q needs tabs and state", name))
	}
	unique("ProjectHeader", tabs)
	if !slices.Contains(tabs, *tab) {
		panic(fmt.Sprintf("project: ProjectHeader %q has no tab %q", name, *tab))
	}
	def(&o.Icon, "folder-kanban")
	t := c.Theme()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(3), t.Space(2), t.Space(3))).Children(func() {
			tile(o.Icon, s.Palette.Accent)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if o.Subtitle != "" {
					kit.Muted(o.Subtitle).FontSize(t.Rem(0.75)).Wrap().FillWidth()
				}
			})
		})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Padding(0, t.Space(1.5))).Children(func() {
				for _, item := range tabs {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(item)
					on := *tab == item
					b := kit.Press(ui.ButtonBase().Label(item).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.NoShrink(true)).Checked(on))
					b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Text, unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
					line := b.AnimateColor("line", s.Palette.Accent.Alpha(0).Mix(t.Accent, unit(on)), ui.Snappy)
					b.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(t.Space(2), t.Space(2.5)))
						// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.5)), s.Radius(999), s.Background(line))
					})
					if b.Clicked() && !on {
						*tab = item
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ProjectHeader", "tab", "tab", *tab)
					}
				}
			})
		})
	})
	return root
}
